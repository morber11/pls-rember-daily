#!/usr/bin/env bash
set -euo pipefail

project_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

output_directory="$project_root/dist"
output_path="$output_directory/PlsRemberDaily"
legacy_windows_resource_path="$project_root/cmd/pls-rember-daily/rsrc.syso"

version=""
build_tags=()

while (($# > 0)); do
    case "${1,,}" in
        -v|-version)
            version="${2:-}"
            if (($# > 1)); then shift; fi
            ;;
        -allowmultipleruns)
            build_tags+=("allowmultipleruns")
            echo "building with AllowMultipleRuns"
            ;;
        -skipstartupdelay)
            build_tags+=("skipstartupdelay")
            echo "building with SkipStartupDelay"
            ;;
        *)
            echo "unknown argument: $1" >&2
            exit 1
            ;;
    esac

    shift
done

if [[ ! "$version" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ ]]; then
    echo "-Version must look like 1.2.3 or 1.2.3-rc.1, got ${version:-nothing}" >&2
    exit 1
fi

version="v${version#v}"

if ! command -v go >/dev/null 2>&1; then
    echo "go was not found" >&2
    exit 1
fi

if ! command -v pkg-config >/dev/null 2>&1; then
    echo "pkg-config was not found" >&2
    exit 1
fi

if ! pkg-config --atleast-version=4.8 gtk4 gtk4-x11; then
    echo "GTK 4.8 or newer X11 development files were not found" >&2
    exit 1
fi

if ! pkg-config --exists x11; then
    echo "X11 development files were not found" >&2
    exit 1
fi

x11_libraries="$(pkg-config --libs gtk4 gtk4-x11 x11)"
if [[ " $x11_libraries " != *" -lX11 "* ]]; then
    echo "pkg-config did not provide the X11 linker library" >&2
    exit 1
fi

if [[ "$(go env CGO_ENABLED)" != "1" ]]; then
    echo "cgo must be enabled to build the Linux application" >&2
    exit 1
fi

cd "$project_root"
mkdir -p "$output_directory"
rm -f -- "$legacy_windows_resource_path" "$output_path"

go test ./...
go vet ./...

echo "building version $version"

build_arguments=(-trimpath -buildvcs=false "-ldflags=-s -X plsremberdaily/internal/update.Version=$version" -o "$output_path")

if ((${#build_tags[@]} > 0)); then
    tags="$(IFS=,; echo "${build_tags[*]}")"
    build_arguments+=(-tags "$tags")
fi

build_arguments+=(./cmd/pls-rember-daily)

go build "${build_arguments[@]}"

echo "built $output_path"
