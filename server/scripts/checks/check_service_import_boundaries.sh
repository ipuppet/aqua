#!/usr/bin/env bash
set -euo pipefail

# Enforce service and IAM subdomain import boundaries.
#
# Rules:
# - A service package may import itself, shared packages and generated proto.
# - Cross-service imports (services/A -> services/B) are forbidden.
# - IAM auth and user subdomains are independent packages: auth may not import
#   user and user may not import auth. Root IAM assembly files (services/iam/*.go)
#   wire both subdomains together and may import either.
# - mono is the composite deployment host and may import every service package.
#
# Optional scope: AQUA_CHECK_TARGET=<service>

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
TARGET="${AQUA_CHECK_TARGET:-}"

if [[ -n "${TARGET}" && ! -d "${SERVER_ROOT}/services/${TARGET}" ]]; then
	echo "service import boundary check skipped: services/${TARGET} not found"
	exit 0
fi

cd "${SERVER_ROOT}"

python3 - "${TARGET}" <<'PY'
from pathlib import Path
import re
import sys

SERVICES_ROOT = Path("services")
TARGET = sys.argv[1].strip()
IMPORT_RE = re.compile(r'^\s*(?:[\w.]+\s+)?"github\.com/ipuppet/aqua/server/services/([^"]+)"')


def owner_scope(path: Path) -> tuple[str, str]:
    """Return (service, subdomain); subdomain is empty for files outside a named subdomain."""
    parts = path.as_posix().split("/")
    service = parts[1]
    subdomain = parts[2] if len(parts) > 3 else ""
    return service, subdomain


def import_scope(path: str) -> tuple[str, str]:
    parts = path.split("/")
    service = parts[0]
    subdomain = parts[1] if len(parts) > 1 else ""
    return service, subdomain


if TARGET:
    roots = [SERVICES_ROOT / TARGET]
else:
    roots = [p for p in sorted(SERVICES_ROOT.iterdir()) if p.is_dir()]

violations: list[str] = []

for root in roots:
    for path in sorted(root.rglob("*.go")):
        file_service, file_subdomain = owner_scope(path)
        if file_service == "mono":
            continue
        for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            match = IMPORT_RE.match(line)
            if match is None:
                continue
            import_service, import_subdomain = import_scope(match.group(1))
            where = f"{path}:{lineno}"
            if import_service != file_service:
                violations.append(f"{where}: {file_service} must not import services/{import_service}")
                continue
            if file_service == "iam" and file_subdomain in ("auth", "user"):
                if import_subdomain in ("auth", "user") and import_subdomain != file_subdomain:
                    violations.append(
                        f"{where}: iam/{file_subdomain} must not import iam/{import_subdomain}"
                    )

if violations:
    print("service import boundary violations detected:")
    for violation in violations:
        print(f"- {violation}")
    sys.exit(1)

print("service import boundary check passed")
PY
