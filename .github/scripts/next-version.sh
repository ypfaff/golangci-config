#!/usr/bin/env bash
# Prints the version that follows the latest version tag, raised by the bump
# given as the only argument: major, minor or patch. Without a version tag it
# prints 1.0.0, whatever the bump.
set -o errexit -o nounset -o pipefail

bump="$1"

tags="$(git tag --list 'v*.*.*' --sort=-version:refname)"
latest="${tags%%$'\n'*}"
if [[ -z "${latest}" ]]; then
  echo "1.0.0"
  exit 0
fi

IFS=. read -r major minor patch <<<"${latest#v}"
case "${bump}" in
  major) echo "$((major + 1)).0.0" ;;
  minor) echo "${major}.$((minor + 1)).0" ;;
  patch) echo "${major}.${minor}.$((patch + 1))" ;;
  *)
    echo "unknown bump: ${bump}" >&2
    exit 1
    ;;
esac
