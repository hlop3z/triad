#[derive(Clone, Debug, PartialEq)]
struct Point {
    x: i32,
}

#[test]
fn assign() {
    // region assign
    let a = Point { x: 1 };
    let mut b = a; // moved: `a` can't be used any more
    b.x = 9;

    let c = b.clone(); // a copy, because you asked for one
    b.x = 0;
    assert_eq!(c.x, 9);
    // endregion
    assert_eq!(b.x, 0);
}

#[test]
fn copy() {
    // region copy
    let mut rows = vec![vec![1], vec![2]];
    let copy = rows.clone(); // always deep for a Vec
    rows[0].push(9);
    assert_eq!(copy, [[1], [2]]);
    // endregion
    assert_eq!(rows[0], [1, 9]);
}

// region change
fn move_right(point: &mut Point) {
    point.x += 1; // allowed only because the caller wrote &mut
}
// endregion

#[test]
fn change() {
    let mut point = Point { x: 1 };
    move_right(&mut point);
    assert_eq!(point.x, 2);
}
