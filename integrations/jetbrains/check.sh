#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
: "${IDE_HOME:?Set IDE_HOME to the PyCharm 2025.1.2 Contents directory}"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
OUT_DIR="$stage" bash integrations/jetbrains/build.sh
unzip -q "$stage/iso-topology-pycharm-mac-arm64.zip" -d "$stage"
jdk="${JAVA_HOME:-$IDE_HOME/jbr/Contents/Home}"
cp="$stage/iso-topology/lib/*:$IDE_HOME/lib/*:$IDE_HOME/lib/modules/*"
"$jdk/bin/javac" --release 21 -encoding UTF-8 -proc:none -cp "$cp" -d "$stage/test" integrations/jetbrains/test/PluginCheck.java
"$jdk/bin/java" -ea -Djava.awt.headless=true -cp "$stage/test:$cp" io.github.nexusfox88.isotopology.PluginCheck "$stage"
