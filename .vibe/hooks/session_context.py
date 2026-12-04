import json
import sys

CONTEXT = (
    "This is the Tools repo (Go scaffold library + templates). "
    "Rules are in AGENTS.md: templates live under templates/<stage>/ with "
    "{{PLACEHOLDER}}s and no unresolved placeholders allowed; before committing run: "
    "gofmt -l . (must be empty), go vet ./..., go test ./...."
)


def main():
    json.load(sys.stdin)
    print(json.dumps({"hook_specific_output": {"additional_context": CONTEXT}}))
    sys.exit(0)


if __name__ == "__main__":
    main()
