#import "@preview/polylux:0.4.0": *

#set page(paper: "presentation-16-9")
#set text(size: 22pt)
#show heading: set block(above: 1.2em, below: 1.2em)

#slide[
  #set align(horizon + center)
  = Floating point numbers
]

#slide[
  == What is floating point?

  Floating point values represent real numbers in a computer.


  Floating point representations have limited precision and range, which may cause unexpected results.


  There were competing floating point representations in the 1960s and 1970s.
  In 1985, IEEE 754 was created.


  The development of IEEE 754 is associated with the creation of the Intel 8087.
  Processors, including GPUs, have support for IEEE 754 in hardware.
]

#slide[
  == Scientific notation

  Floating point representations and scientific notation use the same basic idea.
  They are both normalized ways to represent a number.


  $
    "sign" times "significand" times "base"^"exponent" = "value"
  $


  Example of scientific notation:

  $
    -1 times  9.87231 times 10^2 = -987.231
  $
]

#slide[
  == (continued)

  Both scientific notation and floating point use a single leading non-zero digit in the significand.
  With scientific notation, the digit is $1$ to $9$.
  With floating point, it's $1_2$.
]

#slide[
  == Floating point representations

  Floating point representations:


  $
    (-1)^s times "significand" times 2^("exponent") = "value"
  $


  - The leading 1 in the significand is not stored in the computer, it's implied.
  - The exponent uses a "bias". This makes negative exponents possible without storing a negative integer.


  The exponent determines where the decimal point in the value goes, which is why it's called floating point.
]

#slide[
  == Example representation

  Let's create a 5-bit floating point representation with two bits for the exponent and two bits for the significand.


  Let's call its bits $S, E_0E_1, F_0F_1$, where $S$ is for sign, $E$ is for exponent, and $F$ is for fraction.
  and let's use 1 for the exponent bias.


  One possible set of values for those bits is $S=0, E_0E_1=10, F_0F_1=10$.
  This results in:

  $
    (-1)^(0_2) times 1.10_2 times 2^(10_2-1_2) = \
    1 times 1.10_2 times 2^(1_2) = \
    3.0
  $

]

#slide[
  == Two more examples

  With bit pattern 1 01 01:

  $
    (-1)^(1_2) times 1.01_2 times 2^(01_2-1_2) = \
    -1 times 1.01 times 2^0 = -1.25
  $


  With bit pattern 0 00 01:

  $
    (-1)^0_2 times 1.01_2 times 2^(00_2-1_2) = \
    1 times 1.01_2 times 2^-1 = 1.25 times 0.5 = 0.625
  $


  Now see table 1.
]



#slide[
  == Subnormal values

  The implicit $1.$ in the significand makes values less than 1 jump to 0.
  The last example in the previous slide illustrates this.
  It uses the bit pattern 0 00 01, which is the smallest value in the representation before 0.


  The implicit $1.$ also makes it impossible to represent 0.


  The IEEE 754 introduces _subnormal_ numbers to represent values less than $1$, including 0.


  Let's define subnormal values as any bit pattern where $E_0E_1 = 00$.
  Such values have no implicit 1 in the significand.


  Now see table 2.
]

#slide[
  == ULP

  With the two fraction bits of our 5-bit floating point, the fraction can represent units of $1 / 4$.
  We say that the step size is 0.25.


  When we multiply by the exponent to scale the floating point number, the step size is also scaled.
  When we gain magnitude, we lose absolute precision.


  This compromise is part of floating point.
  The bigger the number, the more absolute precision you lose.


  The step size is called ULP,  Unit in the Last Place.
]

#slide[
  == Precision loss

  The default rounding rule of IEEE 754 is is _round to nearest, ties to even_.
  If we follow that rounding rule for our 5-bit representation, we arrive at:


  $4.0 + 0.5 = 4.0$.


  So, if you add a number smaller than the ULP of the larger one, the addition will have no effect.
]

#slide[
  == Example of precision loss with scaling

  The bigger the number, the more absolute precision you lose.

  So called guard bits provide extra temporary bits used during floating-point arithmetic.
  This helps with accuracy.


  Now see table 4.
]

#slide[
  == Real-world floating point representations

  IEEE 754 defines 16, 32, 64, 128, and 256 bit binary floating point formats.


  https://en.wikipedia.org/wiki/IEEE_754#Formats


  Machine learning has made 16-bit, 8-bit, and 4-bit representations relevant.

]

#slide[
  == (continued)

  32-bit float is `float` in Java and `FLOAT` in MariaDB.


  It's called "single precision" because it uses a single 32-bit word.


  32-bit float has 1 bit for the sign, 8 bits for the exponent, and 23 bits for the significand.
  It uses exponent bias = 127.
]

#slide[
  == (continued)
  A 32-bit float has 23 bits for its significand.
  With the implicit 1, this means the largest number that a 32-bit float can represent before it starts introducing gaps is $24^2 = 16777216$


  Now see table 3.
]

#slide[
  == Representation errors
  
  Representation errors are another class of problems in floating point numbers.
  They happen when a fraction cannot be represented in binary, and the implementation instead stores the nearest value.


  For example, $1/5$ can be exactly represented in decimal, but not in binary.
  $0.2_10$ is $0.001100110011001100110011..._2$.
  The ellipsis is used to indicate that it is _non-terminating_.


  Representation errors accumulate, for example in $0.1 + 0.2$.
  Both numbers may be exactly represented in decimal, but neither can be exactly represented in binary.
]

#slide[
  == (continued)

  So what happens?


  When storing $0.2$ in a 32-bit float, IEEE 754 says it should get rounded to the nearest possible value.


  Since 32-bit float has 23 bits for the significand, the non-terminating bit pattern gets cut off at bit 23.
  The result is the number $0.2000000029802322$.
  Same idea for $0.1$.


  Now see table 4.
]

#slide[
  == What can be represented?

  If all of the prime factors of the denominator in a fraction, such as $1/6$, appear in the list of prime factors of the base, the fraction can be properly represented in that base.


  Is $1/6$ representable in base 10 or base 2?
  Well, the prime factors of $6$ are $2$ and $3$.
  And the prime factors of $10$ are $2$ and $5$.


  So, $3$ is a prime factor of the denominator, but it's _not_ a prime factor of either $10$ or $2$.
  Thus, it cannot be represented in either base $10$ or base $2$.


  That's why $1/6 = 1.666666... = 0.0010101010..._2$
]

#slide[
  == Trivia

  The more prime factors a base has, the more fractions it can represent.
  For example, base 30 has prime factors $2, 3, 5$.


  $30 times 2 = 60$, which is used for time and for angles.
  It can conveniently be divided into halves, thirds, quarters, fifths, sixths, twelves.
]

#slide[
  == NaN and Inf

  IEEE 754 also defines NaN and Inf.
  They are both special cases and have special representations in floating point representations.


  NaN is the result of `0 / 0` in floating point.
  In integer arithmetic, `0 / 0` is a runtime error, if it compiles.


  Inf is the result of any calculation where the value overflows the maximum representable value.
  There is no wrapping around with floating point values, like there is for integers.
]

#slide[
  == Alternatives to IEEE 754

  There are arbitrary precision types such as `BigDecimal` in `java.math`.
  The number of bits for the significand is much larger than for traditional floating point types.


  It's still a fraction stored as a floating point number.
  With libraries such as Apache Commons Numbers, you can represent fractions in a symbolic manner.
  It means precision is always perfect, approximated values are never stored.


  https://commons.apache.org/proper/commons-numbers/userguide/index.html#Fraction
]
