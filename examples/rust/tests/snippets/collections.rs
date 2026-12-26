use std::collections::{HashMap, HashSet};

#[test]
fn list() {
    // region list
    let mut nums = vec![3, 1, 2];
    nums.push(4);
    nums.sort();
    let (first, last) = (nums[0], nums[nums.len() - 1]); // panics if empty
    let middle = &nums[1..3]; // borrows from nums
    let has_two = nums.contains(&2);
    // endregion
    assert_eq!((first, last, middle, has_two), (1, 4, &[2, 3][..], true));
}

#[test]
fn dict() {
    // region dict
    let mut ages = HashMap::from([("Ada", 36)]);
    ages.insert("Lin", 29);
    *ages.entry("Ada").or_insert(0) += 1;
    ages.remove("Lin");
    for (name, age) in &ages {
        println!("{name} {age}"); // random order; BTreeMap sorts by key
    }
    // endregion
    assert_eq!(ages, HashMap::from([("Ada", 37)]));
}

#[test]
fn set() {
    // region set
    let mut seen = HashSet::from(["a", "b"]);
    seen.insert("c");
    let both = &seen & &HashSet::from(["b", "c", "z"]);
    // endregion
    assert_eq!(both, HashSet::from(["b", "c"]));
}

// region tuple
fn min_max(nums: &[i32]) -> Option<(i32, i32)> {
    Some((*nums.iter().min()?, *nums.iter().max()?))
}
// endregion

#[test]
fn tuple() {
    assert_eq!(min_max(&[3, 1, 2]), Some((1, 3)));
    assert_eq!(min_max(&[]), None);
}
