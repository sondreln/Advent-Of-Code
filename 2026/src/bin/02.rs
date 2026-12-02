// Day 2: https://adventofcode.com/2026/day/2
const INPUT: &str = include_str!("../../input/02.txt");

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

    // Paste the puzzle's example between the quotes. The \ skips the first newline.
    const EXAMPLE: &str = "\
roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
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
