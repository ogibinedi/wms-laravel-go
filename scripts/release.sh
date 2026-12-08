#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

usage() {
    cat <<'EOF'
Usage: ./scripts/release.sh <vX.Y.Z | patch | minor | major> [--push] [--skip-ci] [--dry-run]

Examples:
  ./scripts/release.sh v0.0.1
  ./scripts/release.sh patch --dry-run
  ./scripts/release.sh minor --push
EOF
}

TARGET_ARG=""
PUSH=0
SKIP_CI=0
DRY_RUN=0

for arg in "$@"; do
    case "$arg" in
        --push)
            PUSH=1
            ;;
        --skip-ci)
            SKIP_CI=1
            ;;
        --dry-run)
            DRY_RUN=1
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        --*)
            echo "Unknown option: $arg" >&2
            usage >&2
            exit 1
            ;;
        *)
            if [[ -n "$TARGET_ARG" ]]; then
                echo "Unexpected extra argument: $arg" >&2
                usage >&2
                exit 1
            fi
            TARGET_ARG="$arg"
            ;;
    esac
done

if [[ -z "$TARGET_ARG" ]]; then
    echo "Error: version or bump type is required." >&2
    usage >&2
    exit 1
fi

PREV_TAG="$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n 1 || true)"

compute_bump_tag() {
    local bump="$1"
    if [[ -z "$PREV_TAG" ]]; then
        case "$bump" in
            patch) echo "v0.0.1" ;;
            minor) echo "v0.1.0" ;;
            major) echo "v1.0.0" ;;
        esac
        return
    fi

    local raw="${PREV_TAG#v}"
    local major minor patch
    IFS='.' read -r major minor patch <<< "$raw"
    patch="${patch%%-*}"

    case "$bump" in
        patch)
            patch=$((patch + 1))
            ;;
        minor)
            minor=$((minor + 1))
            patch=0
            ;;
        major)
            major=$((major + 1))
            minor=0
            patch=0
            ;;
    esac
    echo "v${major}.${minor}.${patch}"
}

case "$TARGET_ARG" in
    patch|minor|major)
        TAG="$(compute_bump_tag "$TARGET_ARG")"
        ;;
    *)
        TAG="$TARGET_ARG"
        if [[ ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
            echo "Error: invalid SemVer tag '$TAG'. Expected vX.Y.Z (e.g. v0.0.1) or patch|minor|major." >&2
            exit 1
        fi
        ;;
esac

if [[ -n "$(git status --porcelain)" ]]; then
    echo "Error: working tree is not clean. Commit or stash changes before releasing." >&2
    git status --short >&2
    exit 1
fi

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
    echo "Error: tag '${TAG}' already exists locally." >&2
    exit 1
fi

extract_changelog_notes() {
    local ver="${TAG#v}"
    if [[ ! -f CHANGELOG.md ]]; then
        return 1
    fi
    awk -v ver="$ver" '
        BEGIN { found = 0; prefix = "## [" ver "]" }
        index($0, prefix) == 1 { found = 1; print; next }
        found && /^## \[/ { exit }
        found { print }
    ' CHANGELOG.md
}

NOTES="$(extract_changelog_notes || true)"
if [[ -z "${NOTES//[[:space:]]/}" ]]; then
    if [[ -n "$PREV_TAG" ]]; then
        COMMITS="$(git log "${PREV_TAG}..HEAD" --oneline)"
    else
        COMMITS="$(git log -n 10 --oneline)"
    fi
    NOTES="Release ${TAG}

${COMMITS}"
fi

HEAD_SHA="$(git rev-parse --short HEAD)"
BRANCH="$(git rev-parse --abbrev-ref HEAD)"

if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] Target tag   : ${TAG}"
    echo "[dry-run] Target commit: ${HEAD_SHA} (${BRANCH})"
    echo "[dry-run] Previous tag : ${PREV_TAG:-<none>}"
    echo "[dry-run] Tag message  :"
    echo "---"
    echo "$NOTES"
    echo "---"
    exit 0
fi

if [[ "$SKIP_CI" -eq 0 ]]; then
    ./scripts/ci.sh
fi

echo "==> Creating annotated tag ${TAG} at ${HEAD_SHA}..."
git tag -a "$TAG" -m "$NOTES"

echo "==> Rebuilding ./app with embedded version ${TAG}..."
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
go build -ldflags "-s -w -X app/buildinfo.Version=${TAG} -X app/buildinfo.Commit=${HEAD_SHA} -X app/buildinfo.BuildTime=${BUILD_TIME}" -o app .

if [[ "$PUSH" -eq 1 ]]; then
    echo "==> Pushing branch and tag ${TAG} to origin..."
    git push origin HEAD
    git push origin "$TAG"
    echo "Release ${TAG} created and pushed."
else
    echo ""
    echo "Release tag ${TAG} created locally (not pushed)."
    echo "When ready to push, run:"
    echo "  git push origin ${BRANCH} && git push origin ${TAG}"
fi
