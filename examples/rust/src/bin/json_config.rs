// region program
use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)] // an unknown field is an error
struct Config {
    host: String, // required
    #[serde(default = "default_port")]
    port: u16, // optional, with a default
    #[serde(skip_serializing_if = "Option::is_none")]
    proxy: Option<String>, // optional, and None means not set
}

fn default_port() -> u16 {
    8080
}

fn parse(text: &str) -> serde_json::Result<Config> {
    serde_json::from_str(text)
}

fn main() -> serde_json::Result<()> {
    let config = parse(r#"{"host": "localhost"}"#)?;
    println!("{}", serde_json::to_string(&config)?);

    for bad in [r#"{"port": 80}"#, r#"{"host": "a", "prot": 80}"#] {
        if let Err(err) = parse(bad) {
            println!("{err}"); // includes the line and column
        }
    }
    Ok(())
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses() {
        let config = parse(r#"{"host": "a"}"#).unwrap();
        assert_eq!(
            serde_json::to_string(&config).unwrap(),
            r#"{"host":"a","port":8080}"#
        );
        let error = |text| parse(text).unwrap_err().to_string();
        assert!(error(r#"{"port": 80}"#).starts_with("missing field `host`"));
        assert!(
            error(r#"{"host": "a", "prot": 80}"#).starts_with("unknown field `prot`")
        );
        main().unwrap();
    }
}
