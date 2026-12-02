# NXT-1624 probe: a deliberate scan finding, to show that a red required check blocks the merge.
# This pull request is closed unmerged.
import subprocess


def run(cmd: str) -> int:
    return subprocess.call(cmd, shell=True)
