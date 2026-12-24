#!/bin/bash
set -euo pipefail
mkdir -p dist/pkg/DEBIAN dist/pkg/usr/bin
install -m 755 dist/robots-test dist/pkg/usr/bin/robots-test
printf '%s\n' 'Package: robots-test' 'Version: 1.0.0' 'Architecture: arm64' 'Maintainer: RobotsCI Test <test@example.invalid>' 'Description: Robot battery simulator' > dist/pkg/DEBIAN/control
(
  cd dist
  printf '2.0\n' > debian-binary
  tar --owner=0 --group=0 -czf control.tar.gz -C pkg/DEBIAN control
  tar --owner=0 --group=0 -czf data.tar.gz -C pkg usr/bin/robots-test
  ar rcs robots-test.deb debian-binary control.tar.gz data.tar.gz
)
