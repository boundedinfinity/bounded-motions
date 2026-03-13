list:
    just --list

generate:
    cd app && go generate ./...

debug-tui:
    cd app && just debug tui
