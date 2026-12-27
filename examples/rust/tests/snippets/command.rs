use std::{
    io::{self, Write},
    process::{Command, Stdio},
};

#[test]
fn input() -> io::Result<()> {
    // region input
    let mut child = Command::new("git")
        .args(["hash-object", "--stdin"])
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()?;
    // take() closes the input at the end of this line.
    child.stdin.take().unwrap().write_all(b"hello")?;
    let out = child.wait_with_output()?;
    assert!(out.stdout.starts_with(b"b6fc4c6"));
    // endregion
    Ok(())
}

#[test]
fn live() -> io::Result<()> {
    // region live
    // Its output goes straight to your terminal.
    let status = Command::new("git").arg("--version").status()?;
    assert!(status.success());
    // endregion
    Ok(())
}
