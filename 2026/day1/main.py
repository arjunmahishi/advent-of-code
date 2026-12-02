from heapq import nlargest, nsmallest
from math import prod

with open("input") as f:
    nums = [int(row) for row in f.read().strip().split("\n")]
    d = {}
    for n in nums:
        if n not in d:
            d[n] = 1
            continue
        d[n] += 1

    print(prod(nlargest(3, d, d.get))) # part 1
    print(prod(nsmallest(3, d, d.get))) # part 2
