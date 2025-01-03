use std::fs;

fn read_file(filepath: &str) -> Vec<String> {
	let contents = fs::read_to_string(filepath);
	let binding = contents.expect("REASON");
	let lines = binding.split('\n')
		.filter(|c| c.len() > 0)
		.map(|c| c.to_string()).collect();
	lines
}

fn part1() {
	println!("Part 1: {}", 0);
}

fn part2() {
	println!("Part 2: {}", 0);
}

fn main() {
	println!("Year %{YEAR} day %{DAY} - %{TEXT}");
	part1();
	part2();
}
