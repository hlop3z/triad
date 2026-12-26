def check_list():
    # region list
    nums = [3, 1, 2]
    nums.append(4)
    nums.sort()
    first, last = nums[0], nums[-1]
    middle = nums[1:3]
    has_two = 2 in nums
    # endregion
    assert (nums, first, last) == ([1, 2, 3, 4], 1, 4)
    assert (middle, has_two) == ([2, 3], True)


def check_dict():
    # region dict
    ages = {"Ada": 36}
    ages["Lin"] = 29
    ages["Ada"] = ages.get("Ada", 0) + 1
    ages.pop("Lin", None)
    for name, age in ages.items():  # insertion order
        print(name, age)
    # endregion
    assert ages == {"Ada": 37}


def check_set():
    # region set
    seen = {"a", "b"}
    seen.add("c")
    both = seen & {"b", "c", "z"}
    # endregion
    assert both == {"b", "c"}


def check_tuple():
    # region tuple
    def min_max(nums: list[int]) -> tuple[int, int]:
        return min(nums), max(nums)

    low, high = min_max([3, 1, 2])
    # endregion
    assert (low, high) == (1, 3)
