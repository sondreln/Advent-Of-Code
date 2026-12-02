// Day 2: https://adventofcode.com/2026/day/2
const INPUT: &str = include_str!("../../input/02.txt");

fn part1(input: &str) -> i64 {
    let mut count = 0;
    let mut current: usize = 0;

    for c in input.trim().chars() {
        let target = "roygbv".find(c).unwrap();
        let distance = (target + 5 - current) % 6 + 1;
        count += distance;
        current = target
    }

    count as i64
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

    const EXAMPLE: &str = "\
obbvb
";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE), 16);
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE), 0);
    }
}
