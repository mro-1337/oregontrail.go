#!/bin/sh
# Builds the release archives into dist/. Needs Go, zip and tar.
set -e
cd "$(dirname "$0")"
V=$(sed -n 's/^const version = "\(.*\)"/\1/p' main.go)
rm -rf dist && mkdir dist
docs="README.md NOTICE LICENSE-OpenTrail CHANGELOG.md FILE_ID.DIZ docs/SYNCHRONET.txt docs/MYSTIC.txt"
pack() { # os arch name
	d=dist/oregontrail-$V-$3; mkdir "$d"; ext=; [ "$1" = windows ] && ext=.exe
	CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags '-s -w' -o "$d/oregon$ext" .
	cp $docs "$d/"; cp install-xtrn-$1.ini "$d/install-xtrn.ini"
	if [ "$1" = windows ]; then
		for f in "$d"/*.txt "$d"/*.DIZ "$d"/*.ini "$d"/*.md "$d"/NOTICE "$d"/LICENSE*; do sed -i 's/$/\r/' "$f"; done
		(cd dist && zip -qr "oregontrail-$V-$3.zip" "oregontrail-$V-$3")
	else
		tar -C dist --owner=0 --group=0 -czf "dist/oregontrail-$V-$3.tar.gz" "oregontrail-$V-$3"
	fi
	rm -r "$d"
}
pack windows amd64 windows-64bit
pack windows 386 windows-32bit
pack linux amd64 linux-64bit
pack linux 386 linux-32bit
s=dist/oregontrail-$V-source; mkdir "$s"
cp -r go.mod *.go *.ini *.md *.sh NOTICE LICENSE-OpenTrail FILE_ID.DIZ docs internal tools "$s/"
(cd dist && zip -qr "oregontrail-$V-source.zip" "oregontrail-$V-source"); rm -r "$s"
(cd dist && sha256sum *.zip *.tar.gz > SHA256SUMS.txt)
