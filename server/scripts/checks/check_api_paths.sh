#!/usr/bin/env bash
set -euo pipefail

# Enforce the public API path contract:
# - Every google.api.http annotation path starts with /v1/.
# - No legacy API path prefixes or infrastructure terms remain in proto
#   annotations, service gateways, admin HTTP handlers, or nginx gateway config.
# - Search endpoints accept the keyword via the `query` field/parameter.
#
# Optional scope: AQUA_CHECK_TARGET=<service>

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_SERVER_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
TARGET="${AQUA_CHECK_TARGET:-}"

if [[ -n "${ROOT:-}" ]]; then
  SERVER_ROOT="$(cd "$ROOT" && pwd)"
  if [[ -d "$SERVER_ROOT/server" && ! -d "$SERVER_ROOT/proto" ]]; then
    SERVER_ROOT="$SERVER_ROOT/server"
  fi
else
  SERVER_ROOT="$DEFAULT_SERVER_ROOT"
fi
REPO_ROOT="$(cd "$SERVER_ROOT/.." && pwd)"

python3 - "$SERVER_ROOT" "$REPO_ROOT" "$TARGET" <<'PY'
from pathlib import Path
import re
import sys

SERVER_ROOT = Path(sys.argv[1]).resolve()
REPO_ROOT = Path(sys.argv[2]).resolve()
TARGET = sys.argv[3].strip()

FORBIDDEN_SEGMENT_RE = re.compile(r"(?i)(?:^|/)(?:api|admin|blog|iam|passport|user)(?:/|$)")
FORBIDDEN_TERM_RE = re.compile(r"(?i)(?:meili|access-control)")
STRING_LITERAL_RE = re.compile(r'"(?:\\.|[^"\\])*"|`[^`]*`')
HTTP_OPTION_START_RE = re.compile(r"option\s*\(\s*google\.api\.http\s*\)\s*=\s*\{")
HTTP_VERB_PATH_RE = re.compile(r'\b(?:get|post|put|delete|patch)\s*:\s*"([^"]+)"')
SEARCH_REQUEST_RE = re.compile(r"message\s+(?:SearchArticlesRequest|SearchUsersRequest)\s*\{(.*?)\}", re.S)

notes: list[str] = []
violations: list[str] = []


def rel(path: Path) -> str:
    try:
        return str(path.relative_to(REPO_ROOT))
    except ValueError:
        return str(path)


def extract_http_blocks(text: str) -> list[str]:
    blocks: list[str] = []
    for m in HTTP_OPTION_START_RE.finditer(text):
        i = m.end() - 1
        start = i
        depth = 0
        while i < len(text):
            ch = text[i]
            if ch == "{":
                depth += 1
            elif ch == "}":
                depth -= 1
                if depth == 0:
                    blocks.append(text[start : i + 1])
                    break
            i += 1
    return blocks


def check_forbidden(where: str, value: str) -> None:
    for m in FORBIDDEN_SEGMENT_RE.finditer(value):
        violations.append(f"{where}: forbidden legacy path segment {m.group(0)!r} in {value!r}")
    for m in FORBIDDEN_TERM_RE.finditer(value):
        violations.append(f"{where}: forbidden legacy term {m.group(0)!r} in {value!r}")


def collect_proto_files() -> list[Path]:
    proto_root = SERVER_ROOT / "proto"
    if not proto_root.is_dir():
        notes.append(f"skipped proto check: {rel(proto_root)} not found")
        return []
    if TARGET:
        scoped = proto_root / "aqua" / TARGET
        if not scoped.is_dir():
            notes.append(f"skipped proto check: {rel(scoped)} not found")
            return []
        return sorted(scoped.rglob("*.proto"))
    return sorted(proto_root.rglob("*.proto"))


def collect_go_files() -> list[Path]:
    services_root = SERVER_ROOT / "services"
    if not services_root.is_dir():
        notes.append(f"skipped route check: {rel(services_root)} not found")
        return []

    excluded = (services_root / "admin" / "pkg" / "openlist").resolve()
    files: list[Path] = []

    def add(paths) -> None:
        for p in paths:
            if not p.is_file():
                continue
            resolved = p.resolve()
            if resolved == excluded or excluded in resolved.parents:
                continue
            if p not in files:
                files.append(p)

    if not TARGET:
        for svc in sorted(p for p in services_root.iterdir() if p.is_dir()):
            add((svc / "gateway.go",))
        handler_root = services_root / "admin" / "handler"
        if handler_root.is_dir():
            add(handler_root.rglob("*.go"))
    elif TARGET in ("blog", "iam"):
        svc_root = services_root / TARGET
        if not svc_root.is_dir():
            notes.append(f"skipped route check: {rel(svc_root)} not found")
            return []
        add(svc_root.rglob("*.go"))
    elif TARGET == "admin":
        handler_root = services_root / "admin" / "handler"
        if not handler_root.is_dir():
            notes.append(f"skipped route check: {rel(handler_root)} not found")
            return []
        add(handler_root.rglob("*.go"))
    else:
        notes.append(f"skipped route check: no API route scope for target '{TARGET}'")

    return sorted(files)


for proto in collect_proto_files():
    text = proto.read_text(encoding="utf-8")
    for m in SEARCH_REQUEST_RE.finditer(text):
        body = m.group(1)
        if re.search(r"\bkeyword\b", body):
            violations.append(f"{rel(proto)}: search request must use 'query' instead of 'keyword'")
        if not re.search(r"\bstring\s+query\s*=\s*\d+\s*;", body):
            violations.append(f"{rel(proto)}: search request must declare 'string query'")
    blocks = extract_http_blocks(text)
    if "google.api.http" in text and not blocks:
        violations.append(f"{rel(proto)}: failed to parse google.api.http option")
        continue
    for block in blocks:
        for m in HTTP_VERB_PATH_RE.finditer(block):
            path = m.group(1)
            where = f"{rel(proto)} http annotation"
            if not path.startswith("/v1/"):
                violations.append(f"{where}: path must start with /v1/: {path!r}")
            check_forbidden(where, path)


for go_file in collect_go_files():
    text = go_file.read_text(encoding="utf-8")
    for m in STRING_LITERAL_RE.finditer(text):
        raw = m.group(0)
        value = raw[1:-1]
        if not value.startswith("/") or value in ("/", "//"):
            continue
        if "\n" in value or " " in value:
            continue
        check_forbidden(f"{rel(go_file)} route string", value)


nginx_path = REPO_ROOT / "deploy" / "nginx" / "templates" / "default.conf.template"
if not nginx_path.is_file():
    notes.append(f"skipped nginx check: {rel(nginx_path)} not found")
else:
    text = nginx_path.read_text(encoding="utf-8")
    if not re.search(r"location\s+\^~\s+/v1/", text):
        violations.append(f"{rel(nginx_path)}: missing 'location ^~ /v1/' block")
    if "proxy_pass http://$v1_upstream:8080;" not in text:
        violations.append(f"{rel(nginx_path)}: /v1/ must forward to the $v1_upstream upstream map")
    service_location_re = re.compile(
        r"location\s+~\s+\^/(?:\([^)]*(?:admin|blog|iam|passport|user)[^)]*\)|"
        r"(?:admin|blog|iam|passport|user)(?:/|\b))"
    )
    for m in service_location_re.finditer(text):
        violations.append(f"{rel(nginx_path)}: legacy service-prefix location {m.group(0)!r}")
    for m in re.finditer(r"rewrite\s+\^/\((?:admin|blog|iam|passport|user)[^)]*\)", text):
        violations.append(f"{rel(nginx_path)}: legacy service-prefix rewrite {m.group(0)!r}")

    # Every /v1/ resource root is owned by exactly one service process. Derive
    # ownership from the HTTP annotations (the source of truth for gRPC-gateway
    # services) and from the admin Gin handlers, then require the nginx upstream
    # map to match exactly. In mono mode the upstream names resolve to the
    # composite host through container network aliases.
    owners: dict[str, str] = {}
    proto_root = SERVER_ROOT / "proto"
    for proto in sorted(proto_root.rglob("*.proto")):
        parts = proto.relative_to(proto_root).parts
        if len(parts) < 3 or parts[0] != "aqua":
            continue
        svc = parts[1]
        for block in extract_http_blocks(proto.read_text(encoding="utf-8")):
            for m in HTTP_VERB_PATH_RE.finditer(block):
                segments = m.group(1).split("/")
                if len(segments) < 3 or segments[1] != "v1":
                    continue
                root = segments[2]
                previous = owners.setdefault(root, svc)
                if previous != svc:
                    violations.append(
                        f"{rel(proto)}: resource root /v1/{root}/ owned by both {previous} and {svc}"
                    )
    # Admin keeps its routes in Gin handlers instead of proto annotations.
    owners["cache"] = "admin"
    owners["files"] = "admin"

    map_match = re.search(r"map\s+\$uri\s+\$v1_upstream\s*\{(.*?)\}", text, re.S)
    if not map_match:
        violations.append(f"{rel(nginx_path)}: missing 'map $uri $v1_upstream' block")
    else:
        mapped: dict[str, str] = {}
        for line in map_match.group(1).splitlines():
            m = re.match(r"\s*~\^/v1/\(([^)]+)\)(?:\(/\|\$\))?\s+([A-Za-z_][\w-]*)\s*;", line)
            if not m:
                continue
            for root in m.group(1).split("|"):
                if root in mapped:
                    violations.append(f"{rel(nginx_path)}: /v1/{root}/ is mapped more than once")
                mapped[root] = m.group(2)
        for root, owner in sorted(owners.items()):
            if root not in mapped:
                violations.append(f"{rel(nginx_path)}: /v1/{root}/ has no upstream (owner {owner})")
            elif mapped[root] != owner:
                violations.append(
                    f"{rel(nginx_path)}: /v1/{root}/ maps to {mapped[root]} but is owned by {owner}"
                )
        for root in sorted(set(mapped) - set(owners)):
            violations.append(f"{rel(nginx_path)}: upstream root /v1/{root}/ matches no route owner")

if violations:
    print("api path check failed:")
    for note in notes:
        print(f"- {note}")
    for v in violations:
        print(f"- {v}")
    sys.exit(1)

for note in notes:
    print(f"api path check {note}")
print("api path check passed")
PY
