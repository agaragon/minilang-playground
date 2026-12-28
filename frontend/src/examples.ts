export interface Example {
  name: string;
  source: string;
}

export const examples: [Example, ...Example[]] = [
  {
    name: 'Simple Interest',
    source: `// Calculate final amount with rate
let principal = 1000;
let rate = 5;
let years = 3;

let interest = principal * (rate / 100) * years;
let total = principal + interest;

print total; // Output: 1150
`,
  },
  {
    name: 'Fibonacci Sequence',
    source: `// Print the first 10 Fibonacci numbers
let a = 0;
let b = 1;
let count = 0;

while (count < 10) {
  print a;
  let next = a + b;
  a = b;
  b = next;
  count = count + 1;
}
`,
  },
  {
    name: 'Arithmetic Precedence',
    source: `print 2 + 3 * 4;    // 14: multiplication comes first
print (2 + 3) * 4;  // 20: parentheses win
print 10 - 3 - 2;   // 5: left to right
print -2 * -3;      // 6: unary minus binds tightest
`,
  },
  {
    name: 'Variables & Scope',
    source: `let x = 1;
let i = 0;

while (i < 2) {
  let x = 100 + i; // a new variable, only visible in this block
  print x;
  i = i + 1;       // changes the outer variable
}

print x; // still 1
`,
  },
  {
    name: 'Error Demo: Division by Zero',
    source: `let total = 10;
let people = 0;

print total;
print total / people; // fails here, after printing 10
`,
  },
  {
    name: 'Error Demo: Infinite Loop',
    source: `// The VM stops programs that run for too long
let i = 0;
while (i >= 0) {
  i = i + 1;
}
`,
  },
];
