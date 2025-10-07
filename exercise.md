### 🏃 Your Practice Kata: The String Calculator

This kata, adapted from a common exercise, will help you practice several of the concepts discussed, especially around error handling, control flow, and string manipulation. The goal is to build a simple string calculator step-by-step, writing tests for each step before implementing the logic.

**The Core Function:**
Create a function with the following signature:
`func Add(numbers string) (int, error)`

**Your 30-Minute Challenge:**
Try to implement as many of the following steps as you can. Remember to write a test for one requirement at a time, make it pass, and then refactor before moving to the next.

1.  **Empty String:** The method should return `0` for an empty string input.
2.  **Single Number:** It should return the number itself if given a single number (e.g., `"1"` returns `1`).
3.  **Two Numbers:** It should return the sum of two comma-separated numbers (e.g., `"1,2"` returns `3`).
4.  **Unknown Amount of Numbers:** It should handle an unknown amount of numbers (e.g., `"1,2,3,4"` returns `10`).
5.  **Newline Delimiter:** It should handle newlines (`\n`) as a delimiter besides commas (e.g., `"1\n2,3"` returns `6`).
6.  **Custom Delimiter:** Support a single custom delimiter specified in the input. The format will be `"//[delimiter]\n[numbers]"`. For example, `"//;\n1;2"` should return `3`.
7.  **Negative Numbers:** Calling `Add` with a negative number should result in an error. The error message should include all the negative numbers that were provided (e.g., `"1,-2,3,-4"` should yield an error with the message `"negatives not allowed: -2, -4"`).

**Focus and Learning:**

- **Early Steps (1-4)** are great for practicing basic Go syntax and TDD cycles.
- **Middle Steps (5-6)** will challenge your string parsing skills.
- **Final Step (7)** is excellent for practicing robust **error handling** and **data validation** in Go, directly helping you avoid "nil interface" and incorrect value issues by making error states explicit.

### 🔍 How to Get the Most Out of This Exercise

- **Focus on the Process:** Don't worry if you don't complete all steps in 30 minutes. The goal is the practice, not the solution.
- **Experiment:** If you get stuck, try a different approach. Backtracking and trying a new solution is a valid part of the learning process.
- **If You Finish Early:** Think about how you would handle multiple custom delimiters (e.g., `"//[*][%]\n1*2%3"`) or delimiters of any length (e.g., `"//[***]\n1***2***3"`).

I hope this outline and kata help you in your Go studies. Would you like me to elaborate on any of the specific gotchas mentioned in the table?
