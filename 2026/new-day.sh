#!/usr/bin/env bash
# Usage: ./new-day.sh 2   → creates src/bin/02.rs and input/02.txt
set -euo pipefail
cd "$(dirname "$0")"

n=$((10#${1:?usage: ./new-day.sh <day>}))   # 10# so "08" isn't read as octal
day=$(printf '%02d' "$n")
file="src/bin/$day.rs"

if [ -s "$file" ]; then echo "$file already exists"; exit 1; fi
mkdir -p src/bin input
touch "input/$day.txt"   # never overwrites a downloaded input

cat > "$file" <<EOF
// Day $n: https://adventofcode.com/2026/day/$n
const INPUT: &str = include_str!("../../input/$day.txt");

fn part1(input: &str) -> i64 {
    0
}

fn part2(input: &str) -> i64 {
    0
}

fn main() {
    println!("Part 1: {}", part1(INPUT));
    println!("Part 2: {}", part2(INPUT));
}

#[cfg(test)]
mod tests {
    use super::*;

    // Paste the puzzle's example between the quotes. The \\ skips the first newline.
    const EXAMPLE: &str = "\\
";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE), 0); // replace 0 with the expected answer
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE), 0);
    }
}
EOF
echo "Created $file — paste your input into input/$day.txt"
