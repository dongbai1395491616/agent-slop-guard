"""Compiler-grade Python AST static analysis rules for AI code smells."""

from __future__ import annotations

import ast
import hashlib
from dataclasses import dataclass

from .models import RULES, Finding, ScanConfig

_ABSTRACT_DECORATORS = frozenset({"abstractmethod", "abstractproperty", "overload"})
_SUBPROCESS_CALLS = frozenset({"run", "Popen", "call", "check_call", "check_output", "getoutput"})


@dataclass(frozen=True)
class FunctionFingerprint:
    rel_path: str
    func_name: str
    lineno: int
    span: int
    digest: str


def has_inline_ignore(lines: list[str], lineno: int, rule_id: str) -> bool:
    if lineno < 1 or lineno > len(lines):
        return False
    text = lines[lineno - 1]
    if "slop-guard: ignore" in text:
        return True
    return "noqa" in text and (rule_id in text or "ASG" not in text)


def _line_snippet(lines: list[str], lineno: int) -> str:
    return lines[lineno - 1].strip()[:120] if 1 <= lineno <= len(lines) else ""


def _decorator_names(node: ast.FunctionDef | ast.AsyncFunctionDef) -> set[str]:
    names: set[str] = set()
    for dec in node.decorator_list:
        if isinstance(dec, ast.Name):
            names.add(dec.id)
        elif isinstance(dec, ast.Attribute):
            names.add(dec.attr)
    return names


def _is_trivial_silence_stmt(stmt: ast.stmt) -> bool:
    if isinstance(stmt, (ast.Pass, ast.Continue, ast.Break)):
        return True
    if isinstance(stmt, ast.Expr) and isinstance(stmt.value, ast.Constant):
        return True
    if isinstance(stmt, ast.Return):
        if stmt.value is None or isinstance(stmt.value, ast.Constant):
            return True
        if isinstance(stmt.value, (ast.List, ast.Dict, ast.Set, ast.Tuple)):
            has_items = bool(getattr(stmt.value, "elts", None) or getattr(stmt.value, "keys", None))
            return not has_items
    return False


def _is_broad_exception(handler: ast.ExceptHandler) -> bool:
    if handler.type is None:
        return True
    if isinstance(handler.type, ast.Name):
        return handler.type.id in {"Exception", "BaseException"}
    if isinstance(handler.type, ast.Tuple):
        return any(isinstance(elt, ast.Name) and elt.id in {"Exception", "BaseException"} for elt in handler.type.elts)
    return False


def _is_stub_body(body: list[ast.stmt]) -> bool:
    real_stmts = [
        stmt
        for stmt in body
        if not (
            isinstance(stmt, ast.Expr) and isinstance(stmt.value, ast.Constant) and isinstance(stmt.value.value, str)
        )
    ]
    if len(real_stmts) != 1:
        return False
    only = real_stmts[0]
    if isinstance(only, ast.Pass):
        return True
    if isinstance(only, ast.Expr) and isinstance(only.value, ast.Constant) and only.value.value is Ellipsis:
        return True
    if isinstance(only, ast.Raise) and only.exc is not None:
        exc = only.exc
        if isinstance(exc, ast.Name) and exc.id == "NotImplementedError":
            return True
        if isinstance(exc, ast.Call) and isinstance(exc.func, ast.Name) and exc.func.id == "NotImplementedError":
            return True
    return False


def _max_control_nesting(node: ast.AST, depth: int = 0) -> int:
    branch_types = (ast.If, ast.For, ast.AsyncFor, ast.While, ast.Try, ast.With, ast.AsyncWith)
    match_type = getattr(ast, "Match", None)
    is_branch = isinstance(node, branch_types) or (match_type is not None and isinstance(node, match_type))
    next_depth = depth + 1 if is_branch else depth
    deepest = next_depth
    for child in ast.iter_child_nodes(node):
        if not isinstance(child, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            deepest = max(deepest, _max_control_nesting(child, next_depth))
    return deepest


class _Canonicalizer(ast.NodeTransformer):
    """Normalize identifiers & strip docstrings so structurally identical clones hash equally."""

    def visit_FunctionDef(self, node: ast.FunctionDef) -> ast.AST:
        body = list(node.body)
        if (
            body
            and isinstance(body[0], ast.Expr)
            and isinstance(body[0].value, ast.Constant)
            and isinstance(body[0].value.value, str)
        ):
            body = body[1:]
        return ast.FunctionDef(
            name="_fn",
            args=ast.arguments(
                posonlyargs=[],
                args=[ast.arg(arg=f"a{i}") for i in range(len(node.args.args))],
                vararg=ast.arg(arg="va") if node.args.vararg else None,
                kwonlyargs=[ast.arg(arg=f"k{i}") for i in range(len(node.args.kwonlyargs))],
                kw_defaults=[None] * len(node.args.kw_defaults),
                kwarg=ast.arg(arg="kw") if node.args.kwarg else None,
                defaults=[],
            ),
            body=[self.visit(stmt) for stmt in body],
            decorator_list=[],
            returns=None,
        )

    def visit_AsyncFunctionDef(self, node: ast.AsyncFunctionDef) -> ast.AST:
        equiv = ast.FunctionDef(
            name=node.name,
            args=node.args,
            body=node.body,
            decorator_list=node.decorator_list,
            returns=node.returns,
        )
        return self.visit_FunctionDef(equiv)

    def visit_Name(self, node: ast.Name) -> ast.AST:
        return ast.Name(id="_id", ctx=node.ctx)

    def visit_arg(self, node: ast.arg) -> ast.AST:
        return ast.arg(arg="_arg")


def _fingerprint_function(
    rel_path: str,
    node: ast.FunctionDef | ast.AsyncFunctionDef,
    min_lines: int,
) -> FunctionFingerprint | None:
    span = getattr(node, "end_lineno", node.lineno) - node.lineno + 1
    if span < min_lines:
        return None
    canonical = _Canonicalizer().visit(node)
    dumped = ast.dump(canonical, annotate_fields=True, include_attributes=False)
    digest = hashlib.sha256(dumped.encode("utf-8")).hexdigest()[:16]
    return FunctionFingerprint(rel_path, node.name, node.lineno, span, digest)


def _check_except_node(
    node: ast.ExceptHandler,
    rel_path: str,
    lines: list[str],
    cfg: ScanConfig,
) -> Finding | None:
    if "ASG001" in cfg.disabled_rules or has_inline_ignore(lines, node.lineno, "ASG001"):
        return None
    all_silent = bool(node.body) and all(_is_trivial_silence_stmt(s) for s in node.body)
    is_pass_only = len(node.body) == 1 and isinstance(node.body[0], ast.Pass)
    if not (is_pass_only or (_is_broad_exception(node) and all_silent)):
        return None
    meta = RULES["ASG001"]
    return Finding(
        rule_id="ASG001",
        severity=meta.severity,
        file=rel_path,
        line=node.lineno,
        message="Exception handler silently swallows error without logging or re-raising.",
        snippet=_line_snippet(lines, node.lineno),
        fix_hint=meta.fix_hint,
    )


def _check_function_node(
    node: ast.FunctionDef | ast.AsyncFunctionDef,
    rel_path: str,
    lines: list[str],
    cfg: ScanConfig,
    is_test_file: bool,
    in_abstract_cls: bool,
) -> tuple[list[Finding], FunctionFingerprint | None]:
    out: list[Finding] = []
    decs = _decorator_names(node)
    if (
        not is_test_file
        and not in_abstract_cls
        and not (decs & _ABSTRACT_DECORATORS)
        and not node.name.startswith("_")
        and "ASG002" not in cfg.disabled_rules
        and _is_stub_body(node.body)
        and not has_inline_ignore(lines, node.lineno, "ASG002")
    ):
        meta = RULES["ASG002"]
        out.append(
            Finding(
                rule_id="ASG002",
                severity=meta.severity,
                file=rel_path,
                line=node.lineno,
                message=f"Function '{node.name}' is an unimplemented stub (pass / ... / NotImplementedError).",
                snippet=_line_snippet(lines, node.lineno),
                fix_hint=meta.fix_hint,
            )
        )

    if "ASG005" not in cfg.disabled_rules and not has_inline_ignore(lines, node.lineno, "ASG005"):
        span = getattr(node, "end_lineno", node.lineno) - node.lineno + 1
        depth = _max_control_nesting(node, 0)
        if span > cfg.max_func_lines or depth > cfg.max_nesting_depth:
            meta = RULES["ASG005"]
            reason = (
                f"{span} lines (limit {cfg.max_func_lines})"
                if span > cfg.max_func_lines
                else f"nesting depth {depth} (limit {cfg.max_nesting_depth})"
            )
            out.append(
                Finding(
                    rule_id="ASG005",
                    severity=meta.severity,
                    file=rel_path,
                    line=node.lineno,
                    message=f"Function '{node.name}' exceeds complexity budget: {reason}.",
                    snippet=_line_snippet(lines, node.lineno),
                    fix_hint=meta.fix_hint,
                )
            )

    fp = None
    if not is_test_file and "ASG008" not in cfg.disabled_rules:
        fp = _fingerprint_function(rel_path, node, cfg.min_dup_func_lines)
    return out, fp


def _check_call_node(
    node: ast.Call,
    rel_path: str,
    lines: list[str],
    cfg: ScanConfig,
) -> Finding | None:
    lineno = getattr(node, "lineno", 1)
    if "ASG010" in cfg.disabled_rules or has_inline_ignore(lines, lineno, "ASG010"):
        return None
    meta = RULES["ASG010"]
    if isinstance(node.func, ast.Name) and node.func.id in {"eval", "exec"}:
        return Finding(
            rule_id="ASG010",
            severity=meta.severity,
            file=rel_path,
            line=lineno,
            message=f"Unsafe dynamic '{node.func.id}()' execution call.",
            snippet=_line_snippet(lines, lineno),
            fix_hint=meta.fix_hint,
        )
    if isinstance(node.func, ast.Attribute) and node.func.attr in _SUBPROCESS_CALLS:
        for kw in node.keywords:
            if kw.arg == "shell" and isinstance(kw.value, ast.Constant) and kw.value.value is True:
                return Finding(
                    rule_id="ASG010",
                    severity=meta.severity,
                    file=rel_path,
                    line=lineno,
                    message=f"Subprocess call '{node.func.attr}(..., shell=True)' risks command injection.",
                    snippet=_line_snippet(lines, lineno),
                    fix_hint=meta.fix_hint,
                )
    return None


def analyze_python_ast(
    rel_path: str,
    source: str,
    cfg: ScanConfig,
    is_test_file: bool = False,
) -> tuple[list[Finding], list[FunctionFingerprint]]:
    findings: list[Finding] = []
    fingerprints: list[FunctionFingerprint] = []
    lines = source.splitlines()

    try:
        tree = ast.parse(source, filename=rel_path)
    except SyntaxError:
        return findings, fingerprints

    abstract_classes: set[ast.ClassDef] = set()
    parent_map: dict[ast.AST, ast.AST] = {}
    for parent in ast.walk(tree):
        if isinstance(parent, ast.ClassDef):
            for base in parent.bases:
                bname = base.id if isinstance(base, ast.Name) else getattr(base, "attr", "")
                if bname in {"Protocol", "ABC"} or bname.endswith(("Error", "Exception")):
                    abstract_classes.add(parent)
        for child in ast.iter_child_nodes(parent):
            parent_map[child] = parent

    for node in ast.walk(tree):
        if isinstance(node, ast.ExceptHandler):
            item = _check_except_node(node, rel_path, lines, cfg)
            if item is not None:
                findings.append(item)
        elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            parent = parent_map.get(node)
            in_abs = isinstance(parent, ast.ClassDef) and parent in abstract_classes
            fn_findings, fp = _check_function_node(node, rel_path, lines, cfg, is_test_file, in_abs)
            findings.extend(fn_findings)
            if fp is not None:
                fingerprints.append(fp)
        elif isinstance(node, ast.Call) and not is_test_file:
            item = _check_call_node(node, rel_path, lines, cfg)
            if item is not None:
                findings.append(item)

    return findings, fingerprints
