"""Unit tests for compiler-grade Python AST anti-slop rules."""

from __future__ import annotations

from pathlib import Path

from agent_slop_guard.engine import scan_workspace
from agent_slop_guard.models import ScanConfig
from agent_slop_guard.rules_ast import analyze_python_ast


def test_swallowed_exception_detected_and_noqa_honored() -> None:
    code = (
        "def bad():\n"
        "    try:\n"
        "        work()\n"
        "    except Exception:\n"
        "        return None\n"
        "\n"
        "def allowed():\n"
        "    try:\n"
        "        work()\n"
        "    except ValueError:  # noqa: ASG001\n"
        "        pass\n"
    )
    findings, _ = analyze_python_ast("app.py", code, ScanConfig())
    ids = [(f.rule_id, f.line) for f in findings]
    assert ("ASG001", 4) in ids
    assert ("ASG001", 10) not in ids


def test_placeholder_stub_vs_abstractmethod() -> None:
    code = (
        "from abc import ABC, abstractmethod\n"
        "\n"
        "class Base(ABC):\n"
        "    @abstractmethod\n"
        "    def required(self) -> int:\n"
        "        raise NotImplementedError\n"
        "\n"
        "def lazy_agent_func(x: int) -> int:\n"
        "    raise NotImplementedError('TODO')\n"
    )
    findings, _ = analyze_python_ast("service.py", code, ScanConfig())
    stub_lines = [f.line for f in findings if f.rule_id == "ASG002"]
    assert stub_lines == [8]


def test_deep_nesting_and_unsafe_exec() -> None:
    code = (
        "import subprocess\n"
        "\n"
        "def pyramid(items):\n"
        "    for a in items:\n"
        "        if a:\n"
        "            for b in a:\n"
        "                if b:\n"
        "                    while True:\n"
        "                        if b > 1:\n"
        "                            return b\n"
        "\n"
        "def run_unsafe(cmd: str) -> None:\n"
        "    subprocess.run(cmd, shell=True)\n"
        "    eval(cmd)\n"
    )
    findings, _ = analyze_python_ast("danger.py", code, ScanConfig(max_nesting_depth=5))
    rule_ids = {f.rule_id for f in findings}
    assert "ASG005" in rule_ids
    assert len([f for f in findings if f.rule_id == "ASG010"]) == 2


def test_structural_ast_duplicate_clone_across_files(tmp_path: Path) -> None:
    fn_a = (
        "def compute_invoice_totals(records):\n"
        "    subtotal = 0\n"
        "    for entry in records:\n"
        "        if entry.get('active'):\n"
        "            price = entry.get('price', 0)\n"
        "            qty = entry.get('qty', 1)\n"
        "            subtotal += price * qty\n"
        "    tax = round(subtotal * 0.13, 2)\n"
        "    return {'subtotal': subtotal, 'tax': tax, 'total': subtotal + tax}\n"
    )
    fn_b = (
        "def calc_order_summary(rows):\n"
        "    acc = 0\n"
        "    for row in rows:\n"
        "        if row.get('active'):\n"
        "            p = row.get('price', 0)\n"
        "            q = row.get('qty', 1)\n"
        "            acc += p * q\n"
        "    vat = round(acc * 0.13, 2)\n"
        "    return {'subtotal': acc, 'tax': vat, 'total': acc + vat}\n"
    )
    (tmp_path / "billing.py").write_text(fn_a, encoding="utf-8")
    (tmp_path / "checkout.py").write_text(fn_b, encoding="utf-8")

    summary = scan_workspace(tmp_path, cfg=ScanConfig(min_dup_func_lines=8))
    clones = [f for f in summary.findings if f.rule_id == "ASG008"]
    assert len(clones) == 1
    assert clones[0].file == "checkout.py"
