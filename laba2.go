package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Типы узлов AST
type NodeType int

const (
	TypeChar NodeType = iota
	TypeConcat
	TypeUnion
	TypeStar
	TypePlus
	TypeQuestion
	TypeEpsilon
)

// Узел AST
type Node struct {
	Type     NodeType
	Value    rune
	Children []*Node
}

// Генератор строк
type Generator struct {
	alphabet string
	rand     *rand.Rand
}

// Парсер регулярных выражений
type Parser struct {
	input    string
	pos      int
	current  rune
	alphabet string
}

// Генерация строк напрямую из AST
func (g *Generator) GenerateFromAST(node *Node, count int) []string {
	results := []string{}
	seen := make(map[string]bool)

	// Собираем больше кандидатов, чтобы было из чего выбирать при сортировке
	for len(results) < count*5 { // Генерируем в 5 раз больше
		for complexity := 0; complexity <= 15 && len(results) < count*5; complexity++ {
			candidates := g.generateWithComplexity(node, complexity, 2000)

			for _, candidate := range candidates {
				if !seen[candidate] {
					results = append(results, candidate)
					seen[candidate] = true
					if len(results) >= count*5 {
						break
					}
				}
			}
		}
	}

	// ПРАВИЛЬНАЯ лексикографическая сортировка
	sort.Slice(results, func(i, j int) bool {
		// Сначала сравниваем по длине
		if len(results[i]) != len(results[j]) {
			return len(results[i]) < len(results[j])
		}
		// Для одинаковой длины - сравниваем побайтово (лексикографически)
		return results[i] < results[j]
	})

	// Берем только первые count элементов
	if len(results) > count {
		results = results[:count]
	}

	return results
}

// Генерация с ограничением сложности
func (g *Generator) generateWithComplexity(node *Node, complexity int, maxCandidates int) []string {
	if complexity < 0 {
		return []string{}
	}

	switch node.Type {
	case TypeEpsilon:
		return []string{""}
	case TypeChar:
		if node.Value == '.' {
			// Любой символ из алфавита
			result := []string{}
			for _, r := range g.alphabet {
				result = append(result, string(r))
				if len(result) >= maxCandidates {
					break
				}
			}
			return result
		}
		return []string{string(node.Value)}
	case TypeUnion:
		result := []string{}
		for _, child := range node.Children {
			result = append(result, g.generateWithComplexity(child, complexity, maxCandidates)...)
			if len(result) >= maxCandidates {
				break
			}
		}
		return result
	case TypeConcat:
		if len(node.Children) == 0 {
			return []string{""}
		}

		// Распределяем сложность между детьми
		result := []string{}
		firstParts := g.generateWithComplexity(node.Children[0], complexity/2, maxCandidates)

		for _, first := range firstParts {
			if len(node.Children) == 1 {
				result = append(result, first)
			} else {
				restNode := &Node{
					Type:     TypeConcat,
					Children: node.Children[1:],
				}
				restParts := g.generateWithComplexity(restNode, complexity/2, maxCandidates)
				for _, rest := range restParts {
					result = append(result, first+rest)
					if len(result) >= maxCandidates {
						return result
					}
				}
			}
		}
		return result
	case TypeStar:
		// Для звезды генерируем от 0 до случайного количества повторений
		result := []string{""} // ε
		// СЛУЧАЙНОЕ ограничение: от 1 до 5 повторений
		maxIterations := g.rand.Intn(5) + 1

		for i := 1; i <= maxIterations; i++ {
			parts := g.generateMultiple(node.Children[0], i, maxCandidates)
			result = append(result, parts...)
			if len(result) >= maxCandidates {
				break
			}
		}
		return result
	case TypePlus:
		// Для плюса генерируем от 1 до случайного количества повторений
		result := []string{}
		// СЛУЧАЙНОЕ ограничение: от 1 до 5 повторений
		maxIterations := g.rand.Intn(5) + 1

		for i := 1; i <= maxIterations; i++ {
			parts := g.generateMultiple(node.Children[0], i, maxCandidates)
			result = append(result, parts...)
			if len(result) >= maxCandidates {
				break
			}
		}
		return result
	case TypeQuestion:
		result := []string{""}
		childResults := g.generateWithComplexity(node.Children[0], complexity, maxCandidates)
		result = append(result, childResults...)
		return result
	default:
		return []string{}
	}
}

// Генерация multiple повторений
func (g *Generator) generateMultiple(node *Node, count int, maxCandidates int) []string {
	if count == 0 {
		return []string{""}
	}
	if count == 1 {
		return g.generateWithComplexity(node, 10, maxCandidates) // Максимальная сложность для одного элемента
	}

	result := []string{}
	firstParts := g.generateWithComplexity(node, 10, maxCandidates)
	restParts := g.generateMultiple(node, count-1, maxCandidates)

	// для каждой первой и оставшейся части
	for _, first := range firstParts {
		for _, rest := range restParts {
			// соединяем первую и оставшиеся части
			result = append(result, first+rest)
			if len(result) >= maxCandidates {
				return result
			}
		}
	}
	return result
}

// Функции парсера
func NewParser(input string, alphabet string) *Parser {
	p := &Parser{
		input:    input,
		alphabet: alphabet,
		pos:      -1,
	}
	p.next()
	return p
}

// перемещение парсера к след. символу
func (p *Parser) next() {
	p.pos++
	if p.pos < len(p.input) {
		p.current = rune(p.input[p.pos])
	} else {
		p.current = 0
	}
}

// запуск разбора
func (p *Parser) Parse() (*Node, error) {
	// разбор с верхнего уровня
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.current != 0 {
		return nil, fmt.Errorf("неожиданный символ: %c", p.current)
	}
	return node, nil
}

func (p *Parser) parseExpression() (*Node, error) {
	node, err := p.parseTerm() // разбираем первый терм
	if err != nil {
		return nil, err
	}

	for p.current == '|' {
		p.next()
		right, err := p.parseTerm() // разбираем след-ий терм
		if err != nil {
			return nil, err
		}
		node = &Node{
			Type:     TypeUnion,
			Children: []*Node{node, right},
		}
	}

	return node, nil
}

// конкатенация
func (p *Parser) parseTerm() (*Node, error) {
	var nodes []*Node

	for p.current != 0 && p.current != '|' && p.current != ')' {
		factor, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		if factor != nil {
			nodes = append(nodes, factor)
		}
	}

	if len(nodes) == 0 {
		return &Node{Type: TypeEpsilon}, nil
	}

	if len(nodes) == 1 {
		return nodes[0], nil
	}

	return &Node{
		Type:     TypeConcat,
		Children: nodes,
	}, nil
}

func (p *Parser) parseFactor() (*Node, error) {
	node, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	switch p.current {
	case '*':
		p.next()
		return &Node{Type: TypeStar, Children: []*Node{node}}, nil
	case '+':
		p.next()
		return &Node{Type: TypePlus, Children: []*Node{node}}, nil
	case '?':
		p.next()
		return &Node{Type: TypeQuestion, Children: []*Node{node}}, nil
	default:
		return node, nil
	}
}

func (p *Parser) parseAtom() (*Node, error) {
	switch p.current {
	case '(':
		p.next()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if p.current != ')' {
			return nil, fmt.Errorf("ожидается ')'")
		}
		p.next()
		return expr, nil
	case ')', '|', '*', '+', '?', 0:
		return &Node{Type: TypeEpsilon}, nil
	default:
		ch := p.current
		if !strings.ContainsRune(p.alphabet, ch) && ch != '.' {
			return nil, fmt.Errorf("символ '%c' не принадлежит алфавиту '%s'", ch, p.alphabet)
		}
		p.next()
		return &Node{Type: TypeChar, Value: ch}, nil
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var alphabet, regex string
	var iterations int

	fmt.Print("Введите алфавит (например, abc): ")
	fmt.Scanln(&alphabet)
	if alphabet == "" {
		alphabet = "abc"
	}

	fmt.Print("Введите регулярное выражение: ")
	fmt.Scanln(&regex)

	for {
		fmt.Print("Введите число итераций: ")
		_, err := fmt.Scanln(&iterations)
		if err != nil {
			fmt.Println("Ошибка: введите целое число (например, 5).")
			var discard string
			fmt.Scanln(&discard)
			continue
		}
		if iterations <= 0 {
			fmt.Println("Число итераций должно быть положительным.")
			continue
		}
		break
	}

	parser := NewParser(regex, alphabet)
	ast, err := parser.Parse()
	if err != nil {
		fmt.Printf("Ошибка парсинга: %v\n", err)
		return
	}

	// Создаем генератор
	generator := &Generator{
		alphabet: alphabet,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	// Генерируем строки напрямую из AST
	results := generator.GenerateFromAST(ast, iterations)

	fmt.Println("\nРезультаты в лексикографическом порядке:")
	for i, s := range results {
		if s == "" {
			fmt.Printf("%d: ε\n", i+1)
		} else {
			fmt.Printf("%d: %s\n", i+1, s)
		}
	}
}
