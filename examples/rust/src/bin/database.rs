// region program
use anyhow::ensure;
use rusqlite::{Connection, OptionalExtension, Row, params};

#[derive(Debug, PartialEq)]
struct Account {
    name: String,
    cents: i64,
}

impl Account {
    fn from_row(row: &Row) -> rusqlite::Result<Self> {
        Ok(Self { name: row.get("name")?, cents: row.get("cents")? })
    }
}

fn open_db(path: &str) -> rusqlite::Result<Connection> {
    let db = Connection::open(path)?;
    db.execute(
        "CREATE TABLE IF NOT EXISTS accounts
            (name TEXT PRIMARY KEY, cents INTEGER NOT NULL)",
        [],
    )?;
    Ok(db)
}

fn add(db: &Connection, account: &Account) -> rusqlite::Result<()> {
    db.execute(
        "INSERT INTO accounts (name, cents) VALUES (?, ?) ON CONFLICT DO NOTHING",
        params![account.name, account.cents],
    )?;
    Ok(())
}

fn find(db: &Connection, name: &str) -> rusqlite::Result<Option<Account>> {
    let query = "SELECT name, cents FROM accounts WHERE name = ?";
    db.query_row(query, [name], Account::from_row).optional()
}

fn list_all(db: &Connection) -> rusqlite::Result<Vec<Account>> {
    let mut query = db.prepare("SELECT name, cents FROM accounts ORDER BY name")?;
    query.query_map([], Account::from_row)?.collect()
}

fn transfer(
    db: &mut Connection,
    from: &str,
    to: &str,
    cents: i64,
) -> anyhow::Result<()> {
    ensure!(cents > 0, "the amount must be positive");
    let tx = db.transaction()?; // rolls back when dropped without a commit
    let taken = tx.execute(
        "UPDATE accounts SET cents = cents - ? WHERE name = ? AND cents >= ?",
        params![cents, from, cents],
    )?;
    ensure!(taken == 1, "{from} can't pay {cents} cents");
    let given = tx.execute(
        "UPDATE accounts SET cents = cents + ? WHERE name = ?",
        params![cents, to],
    )?;
    ensure!(given == 1, "no account for {to}");
    tx.commit()?;
    Ok(())
}

fn main() -> anyhow::Result<()> {
    let mut db = open_db("bank.db")?;
    add(&db, &Account { name: "Ada".into(), cents: 1000 })?;
    add(&db, &Account { name: "Lin".into(), cents: 0 })?;
    transfer(&mut db, "Ada", "Lin", 250)?;
    for account in list_all(&db)? {
        println!("{} {}", account.name, account.cents);
    }
    if find(&db, "Bob")?.is_none() {
        println!("Bob has no account");
    }
    Ok(())
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn database() {
        let account = |name: &str, cents| Account { name: name.into(), cents };
        let mut db = open_db(":memory:").unwrap();
        add(&db, &account("Ada", 1000)).unwrap();
        add(&db, &account("Lin", 0)).unwrap();
        transfer(&mut db, "Ada", "Lin", 250).unwrap();

        assert_eq!(find(&db, "Lin").unwrap(), Some(account("Lin", 250)));
        assert_eq!(find(&db, "x' OR '1'='1").unwrap(), None);
        for (from, to, cents) in [
            ("Ada", "Lin", 9999),
            ("Ada", "Bob", 1),
            ("Bob", "Ada", 1),
            ("Ada", "Lin", -1),
        ] {
            assert!(transfer(&mut db, from, to, cents).is_err(), "{from} {to} {cents}");
        }
        // Failed transfers changed nothing.
        assert_eq!(list_all(&db).unwrap(), [account("Ada", 750), account("Lin", 250)]);
    }
}
