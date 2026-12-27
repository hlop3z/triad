# region bench
import timeit

from snippets.slug import slugify

runs = 100_000
best = min(timeit.repeat(lambda: slugify("Hello  World"), number=runs))
print(f"{best / runs * 1e9:.0f} ns")
# endregion
