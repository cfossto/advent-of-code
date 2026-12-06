# Day 03 - The battle of rectangular things

I have to admit, this took a toll on my mind a bit and I chased the wrong solution more than once..

At first glance, I recognized it as a mathematical problem at first.
Mainly not as a programming puzzle (if there is even a difference anymore?).
I know, from my background in Data Science, that I could make a sparse solution
and that some matrix manipulation or grid manipulation or pairing of coordinates was in the right direction.

# What went wrong

My eye sight. Not even kidding.
I interpreted the AoC grids and squares as even and uneven rectangles and
thus started to prepare for both.

I was highly successful in my wrong solution, making a dot product helper and
also a very efficient counter that could test for every possible rectangular event within
a finite grid.

However. After a while I noticed they were even squares. That made me lose it completely.

I have to acknowledge that I have been sparing with an AI agent to use it as a feedback partner.
I needed the nudge, because I found the mathematical solution for it, but kept mixing up the
brute force solution (ugly R^3 solution that I would NEVER put in production), my matrix manipulation
efforts and the new (old?) sparse method that I knew was more efficient and general.

So. Methods were mine. Some nudge as with AI. And late at night with brain fog.. Not optimal.

# How I solved it

Actually. Pen and paper. I deduced the mathematical thinking before I even touched the computer.
It was quite liberating. I started testing the different grid variants as coordinates and tried to
make sense of how they could be generalized. That is when it hit me that they were SQUARES.

(Yeah. I have an aversion against squares now. I will center my life in circles and Pi..)

# What I would do differently

I would spend more time googling things. My math was a bit dusty and this has revived some old lectures..
It has really awakened a bit of an urge to re-open a couple of books in my bookshelf.
Mainly a couple of Linear Algebra books from Uni..

# What I learned

1. It is never too late to kill an idea. Some routes are just not adequate. Stop. Think. Redo.
2. A mathematical optimized solution is always better than brute force. Shocker..
3. Sometimes the answer is staring at you. It is right in your face. It is simpler than one expects.
4. Squares.