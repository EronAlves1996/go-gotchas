# String Calculator Kata

This is a Go implementation of the String Calculator code kata, focused on practicing string parsing, error handling, and test-driven development.

## What I Built

A function that takes a string of numbers with various delimiters and returns their sum. The implementation handles:

- Empty strings → returns 0
- Single numbers → returns the number itself
- Multiple numbers with comma/newline delimiters
- Custom delimiters specified with `//[delimiter]\n` syntax
- Negative number validation with descriptive error messages

## Key Observations & Lessons Learned

**Regex vs String Manipulation**: I started with regex for splitting (`[,\n]` pattern) but discovered simpler approaches might be better for maintainability. The character class syntax was tricky - initially used `[%s|\n]` which was incorrect.

**Error Handling in Go**: Learned to collect all validation errors before returning, rather than failing on the first negative. Go's explicit error returns make this pattern natural.

**Test Structure**: Used table-driven tests with sub-tests, which proved excellent for covering multiple scenarios cleanly. The helper functions (`assertNoError`, `assertEquals`) made tests more readable.

**Edge Cases**: Consecutive delimiters creating empty strings was an easy-to-miss edge case that required filtering.

## Code Rationale

The solution uses a sequential approach:

1. Handle empty input first
2. Parse custom delimiter prefix if present
3. Normalize and split input
4. Process numbers while collecting negatives
5. Return early if negatives found, otherwise return sum

I chose to keep the logic linear rather than breaking into many small functions since the workflow is naturally sequential. The regex approach was interesting but I wonder if simple string replacement would be more maintainable.

## Questions for Further Exploration

The current implementation handles single-character custom delimiters. How would I extend it for multi-character delimiters like `[***]`? Would a state machine or parser approach be better than current string splitting?

Also, is the regex version worth the complexity compared to simple string replacement? The performance difference might be negligible for typical inputs, but the regex is harder to reason about.
