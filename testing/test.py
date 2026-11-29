from pathlib import Path
import subprocess
import csv

REPO_ROOT = Path(__file__).resolve().parent.parent
RESULTS_FILE = REPO_ROOT / "testing" / "results" / "singlethread.csv"
RESULTS_FILE.parent.mkdir(parents=True, exist_ok=True)
Tests = [8000, 8500, 9000, 9500, 10000, 1500, 20000, 25000, 30000, 35000]

for i in Tests:
    j = 0
    while j < 10:
        result = subprocess.run(
            ["go", "run", "singlethread/main.go", str(i)],
            cwd=REPO_ROOT,
            capture_output=True,
            text=True,
        )

        data = [
            ["Agents", i],
            ["Seconds", float(result.stdout.split(",")[0])],
            ["Ticks", int(result.stdout.split(",")[1])],
        ]

        with open(RESULTS_FILE, "a", newline="", encoding="utf-8") as file:
            csv.writer(file).writerows(data)

        j = j + 1