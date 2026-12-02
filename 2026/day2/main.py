tr = { 'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6 }
mul = { 'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5 }
best_order = [1,6,5,4,3,2]

def dist(curr, n):
    d = (6 - (curr - n)) % 6
    if d == 0:
        return 6
    return d

with open("input") as f:
    curr = 1
    steps = 0
    color_lookup = {}

    # for s in "roygbvroygbvroygbv":
    for s in f.read().strip():
        color_lookup[tr[s]] = 1 if tr[s] not in color_lookup else color_lookup[tr[s]] + 1
        n = dist(curr, tr[s])
        steps += n
        curr = tr[s]

    print(steps) # part 1

    max_dist = 0
    curr = 1
    for c in best_order:
        if c not in color_lookup: continue
        
        max_dist += dist(curr, c) + (6 * (color_lookup[c] - 1))
        curr = c

    print(max_dist) # part 3

