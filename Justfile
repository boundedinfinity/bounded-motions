m   := "updates"

list:
    just --list

generate:
    cd app && go generate ./...

start:
    cd app && go run ./cmd/bounded-motions gui open

debug-tui:
    cd app && just debug tui

commit:
	git add . || true
	git commit -m "{{ m }}" || true

tag:
	git tag -a $(tag) -m "$(tag)"
	git push origin $(tag)

push: commit
	git push origin master
