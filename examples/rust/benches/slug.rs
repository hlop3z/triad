// region bench
use std::hint::black_box;

use criterion::{Criterion, criterion_group, criterion_main};
use triad_examples::slug::slugify;

fn bench(c: &mut Criterion) {
    // black_box stops the compiler from working out the answer in advance.
    c.bench_function("slugify", |b| b.iter(|| slugify(black_box("Hello  World"))));
}

criterion_group!(benches, bench);
criterion_main!(benches);
// endregion
