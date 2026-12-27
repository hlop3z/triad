import subprocess


def check_input():
    # region input
    done = subprocess.run(
        ["git", "hash-object", "--stdin"],
        input=b"hello",
        stdout=subprocess.PIPE,
        check=True,
    )
    assert done.stdout.startswith(b"b6fc4c6")
    # endregion


def check_live():
    # region live
    # Its output goes straight to your terminal.
    subprocess.run(["git", "--version"], check=True)
    # endregion
