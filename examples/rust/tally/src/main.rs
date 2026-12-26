//! The entry point. It reads arguments, prints, and picks the exit code.

use std::{fs, path::PathBuf};

use anyhow::Context;
use clap::Parser;
use tally::top_words;

#[derive(Parser)]
struct Args {
    path: PathBuf,
    /// How many words to print
    #[arg(long, default_value_t = 10)]
    limit: usize,
}

fn main() -> anyhow::Result<()> {
    let args = Args::parse();
    let text = fs::read_to_string(&args.path)
        .with_context(|| format!("read {}", args.path.display()))?;
    for (word, count) in top_words(&text, args.limit) {
        println!("{count:>5} {word}");
    }
    Ok(())
}
