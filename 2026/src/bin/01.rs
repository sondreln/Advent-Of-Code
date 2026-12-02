// Day 1: https://adventofcode.com/2026/day/1
use std::cmp::Reverse;
use std::collections::HashMap;

const INPUT: &str = include_str!("../../input/01.txt");

fn part1(input: &str) -> i64 {
    let mut counts = HashMap::new();

    // find the three most common IDs
    for line in input.lines() {
        if line.trim().is_empty() {
            continue;
        }
        let id = line.parse::<i64>().unwrap();
        *counts.entry(id).or_insert(0) += 1;
    }

    // sort list of pairs
    let mut pairs = counts.into_iter().collect::<Vec<_>>();
    pairs.sort_by_key(|p| Reverse(p.1));

    let top3 = &pairs[..3];

    (top3[0].0) * (top3[1].0) * (top3[2].0)
}

fn part2(input: &str) -> i64 {
    let mut counts = HashMap::new();

    // find the three most common IDs
    for line in input.lines() {
        if line.trim().is_empty() {
            continue;
        }
        let id = line.parse::<i64>().unwrap();
        *counts.entry(id).or_insert(0) += 1;
    }

    // sort list of pairs
    let mut pairs = counts.into_iter().collect::<Vec<_>>();
    pairs.sort_by_key(|p| p.1);

    let top3 = &pairs[..3];

    (top3[0].0) * (top3[1].0) * (top3[2].0)
}

fn main() {
    println!("Part 1: {}", part1(INPUT));
    println!("Part 2: {}", part2(INPUT));
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE: &str = "\
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76

";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE), 186276);
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE), 193050);
    }
}
