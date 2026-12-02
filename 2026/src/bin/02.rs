// Day 2: https://adventofcode.com/2026/day/2
const INPUT: &str = include_str!("../../input/02.txt");

fn part1(input: &str) -> i64 {
    let mut count: usize = 0;
    let mut current: usize = 0;

    for c in input.trim().chars() {
        let target: usize = "roygbv".find(c).unwrap();
        let distance: usize = (target + 5 - current) % 6 + 1;
        count += distance;
        current = target;
    }

    count as i64
}

// greedy
fn part2(input: &str) -> i64 {
    let mut count: usize = 0;
    let mut current: usize = 0;
    let mut counts: [usize; 6] = [0usize; 6];

    for c in input.trim().chars() {
        let i = "roygbv".find(c).unwrap();
        counts[i] += 1;
    }
        for _ in 0..input.trim().len() {
            for k in 0..6 {
                let t: usize = (current + 6 - k) % 6;
                if counts[t] > 0 {
                    counts[t] -= 1;
                    count += 6 - k;
                    current = t;
                    break;
                }
            }
        }

    count as i64
}

fn main() {
    println!("Part 1: {}", part1(INPUT));
    println!("Part 2: {}", part2(INPUT));
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE1: &str = "\
obbvb
";
    const EXAMPLE2: &str = "\
groovyyoyo
";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE1), 16);
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE2), 55);
    }
}
