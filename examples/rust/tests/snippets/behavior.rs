// region define
trait Priced {
    fn cents(&self) -> u32;
}

struct Book;

impl Priced for Book {
    fn cents(&self) -> u32 {
        900
    }
}

struct Ticket;

impl Priced for Ticket {
    fn cents(&self) -> u32 {
        2500
    }
}
// endregion

// region use
// One type at a time. The compiler builds a version for each, so calls are direct.
fn total_same<T: Priced>(things: &[T]) -> u32 {
    things.iter().map(|thing| thing.cents()).sum()
}

// Mixed types. `dyn` looks the method up at run time, as Go does.
fn total(things: &[Box<dyn Priced>]) -> u32 {
    things.iter().map(|thing| thing.cents()).sum()
}
// endregion

#[test]
fn behavior() {
    assert_eq!(total_same(&[Book, Book]), 1800);
    // region mix
    assert_eq!(total(&[Box::new(Book), Box::new(Ticket)]), 3400);
    // endregion
}

// region extend
trait Shout {
    fn shout(&self) -> String;
}

impl Shout for str {
    fn shout(&self) -> String {
        self.to_uppercase()
    }
}
// endregion

#[test]
fn extend() {
    assert_eq!("hi".shout(), "HI");
}
