use std::{collections::HashMap, hash::Hash};

// region function
fn index_by<K: Eq + Hash, V>(items: Vec<V>, key: impl Fn(&V) -> K) -> HashMap<K, V> {
    items.into_iter().map(|item| (key(&item), item)).collect()
}
// endregion

// region type
#[derive(Default)]
struct Stack<T> {
    items: Vec<T>,
}

impl<T> Stack<T> {
    fn push(&mut self, item: T) {
        self.items.push(item);
    }

    fn pop(&mut self) -> Option<T> {
        self.items.pop()
    }
}
// endregion

#[test]
fn generics() {
    let index = index_by(vec!["go", "rust"], |s| s.len());
    assert_eq!(index, HashMap::from([(2, "go"), (4, "rust")]));
    let mut stack = Stack::default();
    stack.push(1);
    assert_eq!((stack.pop(), stack.pop()), (Some(1), None));
}
