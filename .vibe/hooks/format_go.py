import json
import subprocess
import sys
from pathlib import Path


def main():
    payload = json.load(sys.stdin)
    if payload.get("tool_status") != "success":
        sys.exit(0)

    path = Path(payload.get("tool_input", {}).get("file_path", ""))
    if path.suffix != ".go" or not path.is_file():
        sys.exit(0)

    before = path.read_text()
    result = subprocess.run(["gofmt", "-w", str(path)], capture_output=True, text=True)
    if result.returncode != 0:
        sys.stderr.write(result.stderr)
        sys.exit(1)

    if path.read_text() != before:
        print(json.dumps({
            "hook_specific_output": {
                "additional_context": f"{path} was reformatted with gofmt. Read it again before you edit it.",
            },
        }))
    sys.exit(0)


if __name__ == "__main__":
    main()
