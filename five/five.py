import re
import sys
from collections.abc import Callable



def append(current: int, label: str) -> int:
    text = label[1:-1]
    value = int(text)
    order = 10 ** len(text)
    return current * order + value

def multiply(current: int, label: str) -> int:
    value = int(label[2:-1])
    return current * value

def divide(current: int, label: str) -> int:
    value = int(label[2:-1])
    return current // value

def replace(current: int, label: str) -> int:
    parts = label.split("->")
    old = parts[0][1:]
    new = parts[1][:-1]
    return int(str(current).replace(old, new))

def octal(current: int, _: str) -> int:
    new = 0
    order = 1
    while current > 0:
        new += (current % 8) * order
        order *= 10
        current //= 8
    return new

def backspace(current: int, _: str) -> int:
    return current // 10




def load(button_file: str):
    with open(button_file, "r") as f:
        return f.read().split()



def explore(buttons: list[str], presses: int):
    states: set[int] = set()
    return dfs(states, buttons, presses, 0, 0)

def press_button(self, current: int, label: str) -> int:
    for pattern, fn in self.operations.items():
        if re.fullmatch(pattern, label):
            return fn(current, label)
    raise NotImplementedError

def dfs(states: set[int], buttons: list[str], presses: int, current: int,  depth: int):
    if depth > presses:
        return
    
    if current not in states:
        states.add(current)
        for button in buttons:
            # dfs(self.press_button(current, button), depth + 1)
            pass

def main():
    OPERATIONS: dict[str, Callable[[int, str], int]] = {
        r"\[[0-9]+\]":          append,
        r"\[\*[0-9]+\]":        multiply,
        r"\[/[0-9]+\]":         divide,
        r"\[[0-9]+->[0-9]+\]":  replace,
        r"\[oct\]":             octal,
        r"\[bksp\]":            backspace
    }   


    # Microwave(sys.argv[1], 3)
    # print(micro.buttons)
    # val = 0
    # val = micro.press_button(val, "[9]")
    # print(val)
    # val = micro.press_button(val, "[*5]")
    # print(val)
    # val = micro.press_button(val, "[/2]")
    # print(val)
    # val = micro.press_button(val, "[22->123]")
    # print(val)
    # val = micro.press_button(val, "[oct]")
    # print(val)
    # val = micro.press_button(val, "[bksp]")
    # print(val)


if __name__ == "__main__":
    main()