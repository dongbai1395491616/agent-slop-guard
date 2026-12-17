"""Core data models and rule catalog for agent-slop-guard."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum


class Severity(str, Enum):
    HIGH = "high"
    MEDIUM = "medium"
    LOW = "low"

    @property
    def weight(self) -> int:
        if self is Severity.HIGH:
            return 14
        if self is Severity.MEDIUM:
            return 7
        return 3


@dataclass(frozen=True)
class RuleMeta:
    rule_id: str
    slug: str
    severity: Severity
    title_en: str
    title_zh: str
    roast_zh: str
    roast_en: str
    fix_hint: str


RULES: dict[str, RuleMeta] = {
    "ASG001": RuleMeta(
        rule_id="ASG001",
        slug="swallowed-exception",
        severity=Severity.HIGH,
        title_en="Silent or swallowed exception handler",
        title_zh="静默吞异常（空 except / catch）",
        roast_zh="把报错直接塞进地毯底下，线上炸了连个响儿都听不见——典型 AI 糊弄学。",
        roast_en="Sweeping exceptions under the rug so prod dies in complete silence.",
        fix_hint="Catch narrow exception types, log context or re-raise explicitly.",
    ),
    "ASG002": RuleMeta(
        rule_id="ASG002",
        slug="placeholder-stub",
        severity=Severity.HIGH,
        title_en="Unfinished AI placeholder or TODO stub",
        title_zh="AI 偷懒占位符或未实现空壳",
        roast_zh="‘此处省略一万字实现’都敢直接提交？Agent 摸鱼你也跟着摸？",
        roast_en="'// rest of implementation here' made it into real code. Bold move.",
        fix_hint="Complete the implementation or mark intentional interfaces with @abstractmethod.",
    ),
    "ASG003": RuleMeta(
        rule_id="ASG003",
        slug="conversational-slop-comment",
        severity=Severity.MEDIUM,
        title_en="LLM conversational narration leaked into comments",
        title_zh="AI 对话腔/废话旁白残留注释",
        roast_zh="注释里满屏‘好的，接下来我们导入库’，生怕别人不知道你是 Ctrl+C/V 侠。",
        roast_en="Chatlog narration inside source comments screams zero-review copy-paste.",
        fix_hint="Delete narration comments; comment only non-obvious invariants and why.",
    ),
    "ASG004": RuleMeta(
        rule_id="ASG004",
        slug="god-file-sprawl",
        severity=Severity.MEDIUM,
        title_en="Monolithic god-file exceeding line budget",
        title_zh="单文件无限追加形成上帝文件",
        roast_zh="Agent 每次都在文件末尾无脑续写，这单文件快赶上清明上河图了。",
        roast_en="Agents love appending forever until one file develops its own gravity field.",
        fix_hint="Split cohesive responsibilities into focused modules under 800 lines.",
    ),
    "ASG005": RuleMeta(
        rule_id="ASG005",
        slug="monster-function-nesting",
        severity=Severity.MEDIUM,
        title_en="Oversized function or deep control-flow pyramid",
        title_zh="超长函数或金字塔式深层嵌套",
        roast_zh="if 套 for 再套 try，缩进深得需要买带鱼屏才能看见右括号。",
        roast_en="Control-flow pyramid so deep archaeologists are applying for excavation permits.",
        fix_hint="Use guard clauses / early returns and extract focused helper functions.",
    ),
    "ASG006": RuleMeta(
        rule_id="ASG006",
        slug="type-escape-hatch",
        severity=Severity.MEDIUM,
        title_en="Unscoped type-checker escape hatch (any / bare ignore)",
        title_zh="无脑 any / 裸 ignore 逃避类型检查",
        roast_zh="编译器一报错就糊一张 any / type: ignore 创可贴，掩耳盗铃大师。",
        roast_en="Slapping 'any' or bare 'type: ignore' on compiler errors is duct-tape engineering.",
        fix_hint="Model concrete types or scope ignores to an explicit error code and reason.",
    ),
    "ASG007": RuleMeta(
        rule_id="ASG007",
        slug="debug-artifact-leak",
        severity=Severity.LOW,
        title_en="Leftover debug breakpoint or temporary debug print",
        title_zh="遗留调试断点或临时 DEBUG 打印",
        roast_zh="手术做完了把止血钳忘在病人肚子里——breakpoint / DEBUG 打印还没收。",
        roast_en="Surgery succeeded, except you left the forceps (debug prints) inside the patient.",
        fix_hint="Remove debug statements or route structured diagnostics through a logger.",
    ),
    "ASG008": RuleMeta(
        rule_id="ASG008",
        slug="duplicate-helper-clone",
        severity=Severity.MEDIUM,
        title_en="Structurally duplicated function clone across codebase",
        title_zh="AST 结构级重复造轮子函数",
        roast_zh="AI 不看上下文又原地重造了一个一模一样的轮子，改 Bug 时记得两边一起改哦。",
        roast_en="The agent didn't search the repo and reinvented an identical helper clone.",
        fix_hint="Consolidate structurally identical helpers into one shared module.",
    ),
    "ASG009": RuleMeta(
        rule_id="ASG009",
        slug="context-doc-bloat",
        severity=Severity.HIGH,
        title_en="Bloated or shouting AI agent instruction file",
        title_zh="Agent 规则文档膨胀成“上下文屎山”",
        roast_zh="AGENTS.md 写得比新华字典还厚、满篇感叹号祈祷，AI 还没读代码脑容量先溢出了。",
        roast_en="Your AGENTS.md is a novel of ALL-CAPS begging that poisons every prompt window.",
        fix_hint="Keep root instructions <16 KiB; split workflows into on-demand skills/*/SKILL.md.",
    ),
    "ASG010": RuleMeta(
        rule_id="ASG010",
        slug="unsafe-dynamic-exec",
        severity=Severity.HIGH,
        title_en="Unsafe dynamic eval/exec or shell=True invocation",
        title_zh="高危 eval/exec 或 shell=True 动态拼接执行",
        roast_zh="直接 eval / shell=True 一把梭，黑客看了都要给你磕一个。",
        roast_en="Unfiltered eval/shell=True in agent output: an RCE invitation wrapped in a bow.",
        fix_hint="Pass argument lists with shell=False and parse data safely without eval/exec.",
    ),
}


@dataclass(frozen=True)
class Finding:
    rule_id: str
    severity: Severity
    file: str
    line: int
    message: str
    snippet: str = ""
    fix_hint: str = ""

    def to_dict(self) -> dict[str, object]:
        meta = RULES[self.rule_id]
        return {
            "rule_id": self.rule_id,
            "slug": meta.slug,
            "severity": self.severity.value,
            "file": self.file,
            "line": self.line,
            "message": self.message,
            "snippet": self.snippet,
            "fix_hint": self.fix_hint or meta.fix_hint,
        }


@dataclass
class ScanConfig:
    max_file_lines: int = 800
    max_func_lines: int = 100
    max_nesting_depth: int = 5
    max_context_bytes: int = 16384
    max_context_lines: int = 400
    min_dup_func_lines: int = 8
    disabled_rules: set[str] = field(default_factory=set)
    exclude_globs: list[str] = field(default_factory=list)


@dataclass
class ScanSummary:
    root: str
    files_scanned: int
    lines_scanned: int
    context_files_scanned: int
    findings: list[Finding]
    elegance_score: int
    slop_score: int
    grade: str
    verdict_en: str
    verdict_zh: str
    roast_banner_zh: str
    roast_banner_en: str

    def counts_by_severity(self) -> dict[str, int]:
        counts = {"high": 0, "medium": 0, "low": 0}
        for item in self.findings:
            counts[item.severity.value] += 1
        return counts

    def to_dict(self) -> dict[str, object]:
        return {
            "root": self.root,
            "files_scanned": self.files_scanned,
            "lines_scanned": self.lines_scanned,
            "context_files_scanned": self.context_files_scanned,
            "elegance_score": self.elegance_score,
            "slop_score": self.slop_score,
            "grade": self.grade,
            "verdict_en": self.verdict_en,
            "verdict_zh": self.verdict_zh,
            "counts": self.counts_by_severity(),
            "findings": [f.to_dict() for f in self.findings],
        }
