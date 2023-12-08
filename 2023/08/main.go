package main

import (
	"fmt"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

type Node struct {
	Name  string
	Left  string
	Right string
}

func partOne(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())

	instructions := input[0]
	nodesAsStrings := strings.Split(input[1], util.NewLine())

	nodes := make(map[string]Node, len(nodesAsStrings))
	for _, ns := range nodesAsStrings {
		node := NewNodeFrom(ns)
		nodes[node.Name] = node
	}

	return stepsToFinish(instructions, nodes, "AAA")
}

func partTwo(file util.File) int {
	input := strings.Split(string(file), util.NewLine()+util.NewLine())

	instructions := input[0]
	nodesAsStrings := strings.Split(input[1], util.NewLine())

	currentNodes := make([]Node, 0)
	nodes := make(map[string]Node, len(nodesAsStrings))
	for _, ns := range nodesAsStrings {
		node := NewNodeFrom(ns)
		nodes[node.Name] = node
		if strings.HasSuffix(node.Name, "A") {
			currentNodes = append(currentNodes, node)
		}
	}

	//instructions are circular so we can just find the least common multiple of all paths
	current := stepsToFinish(instructions, nodes, currentNodes[0].Name)
	for _, n := range currentNodes[1:] {
		current = lcm(current, stepsToFinish(instructions, nodes, n.Name))
	}

	return current
}

func NewNodeFrom(line string) Node {
	fields := strings.Fields(line)
	name := fields[0]
	left := fields[2][1 : len(fields[2])-1]
	right := fields[3][:len(fields[3])-1]

	return Node{
		Name:  name,
		Left:  left,
		Right: right,
	}
}

func stepsToFinish(instructions string, nodes map[string]Node, fromNode string) int {
	currentNode := nodes[fromNode]
	steps := 0
	for {
		step := instructions[steps%len(instructions)]
		switch step {
		case 'L':
			currentNode = nodes[currentNode.Left]
		case 'R':
			currentNode = nodes[currentNode.Right]
		default:
			panic(fmt.Sprintf("Unknown step: %v", step))
		}
		steps++
		if strings.HasSuffix(currentNode.Name, "Z") {
			break
		}
	}
	return steps
}

func lcm(a, b int) int {
	return (a * b / gcd(a, b))
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
