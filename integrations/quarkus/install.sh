#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
goal=org.apache.maven.plugins:maven-install-plugin:3.1.2:install-file
test -s lib/deployment.jar || { echo "Run this script from the extracted release." >&2; exit 1; }
mvn -B -ntp "$@" "$goal" -Dfile=lib/parent.pom -DgroupId=io.github.nexusfox88 \
  -DartifactId=iso-topology-quarkus-parent -Dversion=0.1.0 -Dpackaging=pom
for module in runtime deployment; do
  mvn -B -ntp "$@" "$goal" "-Dfile=lib/$module.jar" "-DpomFile=lib/$module.pom"
done
