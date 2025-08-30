start:
	go run ./cmd/terminal

package:
	cd ./release && fyne package --source-dir ../cmd/terminal --os darwin --icon ../../assets/boop.jpg --release --name Boop

.PHONY: start package