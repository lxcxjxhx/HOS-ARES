"""B625 · 导出 Capsule v1.1 合同 schema；手写合同由 tests/unit/test_contract_freeze.py 守。"""

from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

TARGET = ROOT / "contracts" / "capsule-v1.1.schema.json"


def capsule_schema() -> dict[str, object]:
    from hos_ares_core.evidence import CapsuleDoc

    return CapsuleDoc.model_json_schema()


def render(schema: dict[str, object]) -> str:
    return json.dumps(schema, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def main() -> int:
    TARGET.parent.mkdir(parents=True, exist_ok=True)
    TARGET.write_text(render(capsule_schema()), encoding="utf-8", newline="\n")
    print(f"contracts: wrote {TARGET.relative_to(ROOT).as_posix()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
