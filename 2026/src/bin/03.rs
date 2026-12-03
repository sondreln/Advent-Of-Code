use std::collections::HashSet;

// Day 3: https://adventofcode.com/2026/day/3
const INPUT: &str = include_str!("../../input/03.txt");

fn part1(input: &str) -> i64 {
    let grid: Vec<&[u8]> = input.lines().map(|l: &str| l.as_bytes()).collect();
    let rows: usize = grid.len();
    let cols: usize = grid[0].len();
    let mut count: i64 = 0;

    for r in 0..rows {
        for c in 0..cols {
            // skrip the cell if its not a tree
            if grid[r][c] != b'#' {
                continue;
            }

            let max_k = (rows - 1 - r).min(cols - 1 -c);
            for k in 1..=max_k {
                // if the other three corners are trees, count += 1
                if grid[r][c + k] == b'#' && grid[r + k][c] == b'#' && grid[r+k][c+k] == b'#' {
                    count += 1;
                }
            }
        }
    }
    count
}

fn part2(input: &str) -> i64 {
    let mut trees: Vec<(i32, i32)> = Vec::new();
    for (r, line) in input.lines().enumerate() {
        for (c, ch) in line.bytes().enumerate() {
            if ch == b'#' {
                trees.push((r as i32, c as i32));
            }
        }
    }
    let set: HashSet<(i32, i32)> = trees.iter().copied().collect();

    let mut count: i64 = 0;
    for &(r1, c1) in &trees {
        for &(r2, c2) in &trees {
            // skip if both are the same tree
            if r1 == r2 && c1 == c2 {
                continue;
            }
            
            let (dr, dc) = (r2 - r1, c2 - c1);
            // build c and d from w = (dc, -dr)
            let c: (i32, i32) = (r2 + dc, c2 - dr);
            let d: (i32, i32) = (r1 + dc, c1 - dr);

            // if both are in 'set', count += 1
            if set.contains(&c) && set.contains(&d) {
                count += 1;
            }
        }
    }


    count / 4
}

fn main() {
    println!("Part 1: {}", part1(INPUT));
    println!("Part 2: {}", part2(INPUT));
}

#[cfg(test)]
mod tests {
    use super::*;

    const EXAMPLE1: &str = "\
#.#.#
.....
#.#.#
.....
#.#.#
";
    const EXAMPLE2: &str = "\
#.###
.##.#
##.##
.#.#.
.##.#
";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE1), 5);
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE2), 5);
    }
}
