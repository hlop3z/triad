// region program
use std::{
    collections::BTreeMap,
    env,
    fs::File,
    io::{BufRead, BufReader, BufWriter, Write},
    path::Path,
};

use anyhow::{Context, bail};

type Counts = BTreeMap<String, usize>; // sorted by key

fn count_levels(path: &Path) -> anyhow::Result<Counts> {
    // io::Error doesn't name the path, so add it.
    let log = File::open(path).with_context(|| format!("open {}", path.display()))?;
    let mut counts = Counts::new();
    for line in BufReader::new(log).lines() {
        let line = line.with_context(|| format!("read {}", path.display()))?;
        let level = line.split(' ').next().unwrap_or_default();
        *counts.entry(level.to_string()).or_default() += 1;
    }
    Ok(counts)
}

fn write_report(path: &Path, counts: &Counts) -> anyhow::Result<()> {
    let report =
        File::create(path).with_context(|| format!("create {}", path.display()))?;
    let mut out = BufWriter::new(report);
    for (level, count) in counts {
        writeln!(out, "{level},{count}")?;
    }
    out.flush()?; // dropping the writer would hide a failed write
    Ok(())
}

fn main() -> anyhow::Result<()> {
    let args: Vec<String> = env::args().skip(1).collect();
    let [log, report] = args.as_slice() else {
        bail!("usage: files LOG REPORT");
    };
    write_report(report.as_ref(), &count_levels(log.as_ref())?)
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reports() {
        let dir = tempfile::tempdir().unwrap();
        let (log, report) = (dir.path().join("log"), dir.path().join("report"));
        std::fs::write(&log, "WARN a\nINFO b\nWARN c\n").unwrap();
        write_report(&report, &count_levels(&log).unwrap()).unwrap();
        assert_eq!(std::fs::read_to_string(report).unwrap(), "INFO,1\nWARN,2\n");
        assert!(count_levels(&dir.path().join("nope")).is_err());
    }
}
