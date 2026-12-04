import sys


def test_pattern(pattern: list[str], line: list[str]) -> bool:
    # print(''.join(pattern))
    size = len(pattern)
    for i in range(size, len(line) + 1, size):
        match = line[i : min(i + size, len(line))]
        for j in range(len(match)):
            if pattern[j] == '?':
                pattern[j] = match[j]
            
            if match[j] != pattern[j] and match[j] != '?':
                # print(f"\tFail: {''.join(match)} ({i}:{min(i + size, len(line))})")
                return False
    # print("\tSuccess")
    return True

def get_cost(line: list[str]) -> int:
    for size in range(1, len(line) + 1):
        pattern = line[:size]
        if test_pattern(pattern, line):
            return size
    
    return len(line)

def main():
    with open(sys.argv[1], "r") as f:
        lines = f.readlines()

    total = 0
    for line in lines:
        total += get_cost(list(line.strip()))
    print(f"Part 1: {total}")

    combined = []
    for line in lines:
        combined += list(line.strip())

    print(f"Part 2: {get_cost(combined)}")

if __name__ == "__main__":
    main()