#include <iostream>
#include <fstream>
#include <vector>
#include <string>

using namespace std;

vector<string> read_file(const string& filepath){
	ifstream ifs;
	ifs.open(filepath);
	string line;
	vector<string> ret;
	while(getline(ifs, line)){
		ret.push_back(line);
	}
	return ret;
}

void part1(){
	cout << "Part 1:" << 0 << endl;
}

void part2(){
	cout << "Part 2:" << 0 << endl;
}

int main(int argc, char** argv) {
	cout << "Year %{YEAR} day %{DAY} - %{TEXT}" << endl;
	part1();
	part2();
}

