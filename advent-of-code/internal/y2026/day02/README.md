# Day02 - The robot that went

This was a fun assignment. As of this commit, I have only completed the first half of the puzzle. However, I already have an idea for how to maximize the travel of our friend—the bot—with just a few minor changes.

## How did it start?

From the beginning, a few things stood out to me:
1. We are working inside a fixed, repeating space of 6 states.
2. A 6-bit mask (or just 3 bits for indexing) is enough to represent every color.
3. This could probably be solved using pure bitwise operations.
4. Basic modular arithmetic could save me a lot of trouble here.

I actually started out trying to solve this with bitmasks and binary shifts, only to scrap it when I realized I was over-engineering the problem. Instead, I settled on a clean modular arithmetic approach.

## How did I think?

In a fixed, repeating 6-state space, each color can be represented by a 0-based index from 0 to 5, making one full cycle 6 steps long. As we follow the input instructions, we need to track both where we are (curr) and where we are going (next).

Because the sequence repeats in a circle rather than a straight line, simple subtraction (next - curr) is not enough—crossing the boundary from 5 back to 0 produces a negative number. To measure forward movement accurately across that circular boundary, we add the cycle length (6) and apply modulo 6:

```Go 
d := (next - curr + 6) % 6
```

This wraps negative differences into positive forward steps while keeping standard forward moves within the 0–5 range. Finally, because landing on the same color requires a full revolution rather than 0 steps, any modulo result of 0 is treated as 6.