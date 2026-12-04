// Day 4: https://adventofcode.com/2026/day/4
const INPUT: &str = include_str!("../../input/04.txt");

fn part1(input: &str) -> i64 {
    let mut total: i64 = 0;
    for line in input.lines() {
        total += min_instructions(line);
    }
    total
}

fn min_instructions(s: &str) -> i64 {
    let n: usize = s.len();
    for p in 1..=n {
        if fits(s, p) {
            return p as i64
        }
    }

    0
}

fn fits(s: &str, p: usize) -> bool {
    let mut slot: Vec<Option<u8>> = vec![None; p];
    for (i, c) in s.bytes().enumerate() {
        if c == b'?' {
            continue;
        }
        let k: usize = i % p;
        if slot[k].is_none(){
            slot[k] = Some(c);
        } else if slot[k] != Some(c) {
            return false
        }
    }
    true
}

fn part2(input: &str) -> i64 {
    let mut line: String = String::new();
    for lines in input.lines() {
        line.push_str(lines);
    }

    min_instructions(line.trim())
}

fn main() {
    println!("Part 1: {}", part1(INPUT));
    println!("Part 2: {}", part2(INPUT));
}

#[cfg(test)]
mod tests {
    use super::*;

    /**
     * rgbrgbrgbr   => rgb      (rgb|rgb|rgb|r)     = 3
     * ?rv          => vr       (vr|v)              = 2
     * o??v???y     => ovyvo    (ovyvo|ovy)         = 5
     * ??bg?v??     => bvbg     (bvbg|bvbg)         = 4
     * ??b?????     => b        (b|b|b|b|b|b|b|b)   = 1
     * ???          => r        (r|r|r)             = 1
     */
    const EXAMPLE1: &str = "\
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
";
    const EXAMPLE2: &str = "\
rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r
";

    #[test]
    fn part1_example() {
        assert_eq!(part1(EXAMPLE1), 16);
    }

    #[test]
    fn part2_example() {
        assert_eq!(part2(EXAMPLE2), 16);
    }
}
