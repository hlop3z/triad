// region program
use std::{process::Stdio, time::Duration};

use anyhow::{Context, ensure};
use tokio::{process::Command, time::timeout};

/// Runs a program and returns what it printed.
async fn run(name: &str, args: &[&str], limit: Duration) -> anyhow::Result<String> {
    let running = Command::new(name)
        .args(args)
        .stdin(Stdio::null()) // never wait for someone to type
        .kill_on_drop(true) // stops the program when the timeout drops it
        .output();
    let out = timeout(limit, running)
        .await
        .with_context(|| format!("{name} took over {limit:?}"))?
        .with_context(|| format!("can't start {name}"))?;

    // A failed program is still `Ok`, so check the exit code yourself.
    let stderr = String::from_utf8_lossy(&out.stderr);
    ensure!(out.status.success(), "{name}: {}: {}", out.status, stderr.trim());
    Ok(String::from_utf8(out.stdout)?.trim().to_string())
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let args = ["rev-parse", "--short", "HEAD"];
    println!("Building commit {}", run("git", &args, Duration::from_secs(10)).await?);
    Ok(())
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn runs() {
        let limit = Duration::from_secs(10);
        let version = run("git", &["--version"], limit).await.unwrap();
        assert!(version.starts_with("git version"));

        let failed = run("git", &["nope"], limit).await.unwrap_err();
        assert!(failed.to_string().contains("not a git command"), "{failed}");
        let missing = run("no-such-program", &[], limit).await.unwrap_err();
        assert!(missing.to_string().contains("can't start"), "{missing}");
        let slow = run("git", &["--version"], Duration::ZERO).await.unwrap_err();
        assert!(slow.to_string().contains("took over"), "{slow}");
    }
}
