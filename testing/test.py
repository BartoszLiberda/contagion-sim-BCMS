from pathlib import Path
import subprocess
import csv

REPO_ROOT = Path(__file__).resolve().parent.parent
SINGLE_RESULTS_FILE = REPO_ROOT / "testing" / "results" / "singlethread.csv"
SINGLE_RESULTS_FILE.parent.mkdir(parents=True, exist_ok=True)
MULTI_RESULTS_FILE = REPO_ROOT / "testing" / "results" / "multithreaded.csv"
MULTI_RESULTS_FILE.parent.mkdir(parents=True, exist_ok=True)
Tests = [7000, 8000, 9000, 10000, 11000, 12000, 13000, 14000, 15000, 16000, 17000, 18000, 19000, 20000, 21000, 22000, 23000, 24000, 25000, 26000, 27000, 28000, 29000, 30000]

for i in Tests:
    j = 0
    while j < 5:
        result = subprocess.run(
            ["go", "run", "singlethread/main.go", str(i)],
            cwd=REPO_ROOT,
            capture_output=True,
            text=True,
        )

        singlethreadData = [
            ["Agents", i],
            ["Seconds", float(result.stdout.split(",")[0])],
            ["Ticks", int(result.stdout.split(",")[1])],
        ]

        result = subprocess.run(
        ["go", "run", "multithread/main.go", str(i)],
        cwd=REPO_ROOT,
        capture_output=True,
        text=True,
        )
        
        multithreadData = [
            ["Agents", i],
            ["Seconds", float(result.stdout.split(",")[0])],
            ["Ticks", int(result.stdout.split(",")[1])],
        ]

        with open(SINGLE_RESULTS_FILE, "a", newline="", encoding="utf-8") as file:
            csv.writer(file).writerows(singlethreadData)

        with open(MULTI_RESULTS_FILE, "a", newline="", encoding="utf-8") as file:
                    csv.writer(file).writerows(multithreadData)

        j = j + 1