import subprocess
import sys


class CommandError(Exception):
    pass


def run(*args: str, timeout: float = 10) -> str:
    """Run a program and return what it printed."""
    try:
        done = subprocess.run(
            args,
            capture_output=True,
            encoding="utf-8",
            stdin=subprocess.DEVNULL,  # never wait for someone to type
            timeout=timeout,  # stops the program, then raises
            check=True,  # raises when the exit code isn't 0
        )
    except subprocess.CalledProcessError as exc:
        message = f"{args[0]} exited with {exc.returncode}: {exc.stderr.strip()}"
        raise CommandError(message) from exc
    except subprocess.TimeoutExpired as exc:
        raise CommandError(f"{args[0]} took over {timeout} s") from exc
    except OSError as exc:  # not installed, or not allowed to run
        raise CommandError(f"can't start {args[0]}: {exc}") from exc
    return done.stdout.strip()


def main() -> int:
    try:
        print("Building commit", run("git", "rev-parse", "--short", "HEAD"))
    except CommandError as exc:
        print(exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
