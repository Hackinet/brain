package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	Version       = "0.1.0"
	BrainDir      = ".brain"
	NodesFile     = "nodes.jsonl"
	RelationsFile = "relations.jsonl"
)

type Node struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type Relation struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Target    string `json:"target"`
	Text      string `json:"text,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "init":
		cmdInit()
	case "version":
		fmt.Printf("brain %s\n", Version)
	case "help", "--help", "-h":
		printHelp()
	case "node", "note":
		if len(os.Args) < 3 {
			fmt.Println("Usage: brain node <create|list|show|edit|delete> [args]")
			os.Exit(1)
		}
		handleNodeCommand(os.Args[2:])
	case "relation", "rel":
		if len(os.Args) < 3 {
			fmt.Println("Usage: brain relation <create|list|show|edit|delete> [args]")
			os.Exit(1)
		}
		handleRelationCommand(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		fmt.Println("Run 'brain help' for usage.")
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`brain %s - A CLI tool for graph nodes and relations

USAGE:
    brain <command> [args]

COMMANDS:
    init                       Initialize .brain directory in current project
    node create <text>         Create a new node with the given text
    node list                  List all nodes
    node show <id>             Show details of a node
    node edit <id> <text>      Edit a node's text (overwrites)
    node delete <id>           Delete a node and its relations
    note                       Alias for 'node'
    relation create <src> <tgt> [-t text]
                               Create a relation from source to target
    relation list              List all relations
    relation show <id>         Show details of a relation
    relation edit <id> <text>  Edit a relation's text (overwrites)
    relation delete <id>       Delete a relation
    rel                        Alias for 'relation'
    version                    Show version
    help                       Show this help

EXAMPLES:
    brain init
    brain node create "My first idea"
    brain note create "Same as node"
    brain relation create n-abc123 n-def456 -t "leads to"
    brain node show n-abc

STORAGE:
    Data is stored in .brain/ as JSONL files (git-friendly).
`, Version)
}

// --- Path helpers ---

func findBrainPath() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for {
		brainPath := filepath.Join(dir, BrainDir)
		if info, err := os.Stat(brainPath); err == nil && info.IsDir() {
			return brainPath
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}

func getBrainPath() (string, error) {
	path := findBrainPath()
	if path == "" {
		return "", fmt.Errorf("no .brain directory found. Run 'brain init' first")
	}
	return path, nil
}

func generateID(prefix string) string {
	id := uuid.New().String()
	return fmt.Sprintf("%s-%s", prefix, id[:8])
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// --- JSONL helpers ---

func loadJSONL[T any](filepath string) ([]T, error) {
	file, err := os.Open(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return []T{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var records []T
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var record T
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, scanner.Err()
}

func saveJSONL[T any](filepath string, records []T) error {
	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, record := range records {
		data, err := json.Marshal(record)
		if err != nil {
			return err
		}
		file.Write(data)
		file.WriteString("\n")
	}

	return nil
}

func appendJSONL[T any](filepath string, record T) error {
	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	file.Write(data)
	file.WriteString("\n")

	return nil
}

// --- Find by ID (supports partial matching) ---

func findNodeByID(nodes []Node, id string) *Node {
	// Exact match first
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
	}

	// Partial match
	var matches []*Node
	for i := range nodes {
		if strings.Contains(nodes[i].ID, id) {
			matches = append(matches, &nodes[i])
		}
	}

	if len(matches) == 1 {
		return matches[0]
	}
	if len(matches) > 1 {
		ids := make([]string, len(matches))
		for i, m := range matches {
			ids[i] = m.ID
		}
		fmt.Fprintf(os.Stderr, "Ambiguous ID '%s', matches: %v\n", id, ids)
		return nil
	}

	return nil
}

func findRelationByID(relations []Relation, id string) *Relation {
	// Exact match first
	for i := range relations {
		if relations[i].ID == id {
			return &relations[i]
		}
	}

	// Partial match
	var matches []*Relation
	for i := range relations {
		if strings.Contains(relations[i].ID, id) {
			matches = append(matches, &relations[i])
		}
	}

	if len(matches) == 1 {
		return matches[0]
	}
	if len(matches) > 1 {
		ids := make([]string, len(matches))
		for i, m := range matches {
			ids[i] = m.ID
		}
		fmt.Fprintf(os.Stderr, "Ambiguous ID '%s', matches: %v\n", id, ids)
		return nil
	}

	return nil
}

// --- Init command ---

func cmdInit() {
	brainPath := filepath.Join(".", BrainDir)

	if info, err := os.Stat(brainPath); err == nil && info.IsDir() {
		fmt.Printf(".brain directory already exists at %s\n", brainPath)
		return
	}

	if err := os.Mkdir(brainPath, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create .brain directory: %v\n", err)
		os.Exit(1)
	}

	// Create empty files
	os.WriteFile(filepath.Join(brainPath, NodesFile), []byte{}, 0644)
	os.WriteFile(filepath.Join(brainPath, RelationsFile), []byte{}, 0644)

	fmt.Printf("Initialized .brain directory at %s\n", brainPath)
	fmt.Println("You can now create nodes with: brain node create \"your text\"")
}

// --- Node commands ---

func handleNodeCommand(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: brain node <create|list|show|edit|delete> [args]")
		os.Exit(1)
	}

	switch args[0] {
	case "create":
		if len(args) < 2 {
			fmt.Println("Usage: brain node create <text>")
			os.Exit(1)
		}
		cmdNodeCreate(strings.Join(args[1:], " "))
	case "list":
		cmdNodeList()
	case "show":
		if len(args) < 2 {
			fmt.Println("Usage: brain node show <id>")
			os.Exit(1)
		}
		cmdNodeShow(args[1])
	case "edit":
		if len(args) < 3 {
			fmt.Println("Usage: brain node edit <id> <text>")
			os.Exit(1)
		}
		cmdNodeEdit(args[1], strings.Join(args[2:], " "))
	case "delete":
		if len(args) < 2 {
			fmt.Println("Usage: brain node delete <id>")
			os.Exit(1)
		}
		cmdNodeDelete(args[1])
	default:
		fmt.Fprintf(os.Stderr, "Unknown node command: %s\n", args[0])
		os.Exit(1)
	}
}

func cmdNodeCreate(text string) {
	brainPath := findBrainPath()
	if brainPath == "" {
		brainPath = filepath.Join(".", BrainDir)
		os.Mkdir(brainPath, 0755)
	}

	node := Node{
		ID:        generateID("n"),
		Text:      text,
		CreatedAt: nowISO(),
	}

	nodesFile := filepath.Join(brainPath, NodesFile)
	if err := appendJSONL(nodesFile, node); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create node: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created node: %s\n", node.ID)
	fmt.Printf("  text: %s\n", node.Text)
}

func cmdNodeList() {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	nodes, err := loadJSONL[Node](filepath.Join(brainPath, NodesFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load nodes: %v\n", err)
		os.Exit(1)
	}

	if len(nodes) == 0 {
		fmt.Println("No nodes found.")
		return
	}

	for _, node := range nodes {
		fmt.Printf("%s: %s\n", node.ID, node.Text)
	}
}

func cmdNodeShow(id string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	nodes, err := loadJSONL[Node](filepath.Join(brainPath, NodesFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load nodes: %v\n", err)
		os.Exit(1)
	}

	node := findNodeByID(nodes, id)
	if node == nil {
		fmt.Fprintf(os.Stderr, "Node '%s' not found.\n", id)
		os.Exit(1)
	}

	fmt.Printf("ID:         %s\n", node.ID)
	fmt.Printf("Text:       %s\n", node.Text)
	fmt.Printf("Created:    %s\n", node.CreatedAt)
	if node.UpdatedAt != "" {
		fmt.Printf("Updated:    %s\n", node.UpdatedAt)
	}

	// Show relations
	relations, _ := loadJSONL[Relation](filepath.Join(brainPath, RelationsFile))

	var outgoing, incoming []Relation
	for _, r := range relations {
		if r.Source == node.ID {
			outgoing = append(outgoing, r)
		}
		if r.Target == node.ID {
			incoming = append(incoming, r)
		}
	}

	if len(outgoing) > 0 {
		fmt.Println("Outgoing relations:")
		for _, r := range outgoing {
			label := ""
			if r.Text != "" {
				label = fmt.Sprintf(" (%s)", r.Text)
			}
			fmt.Printf("  -> %s%s\n", r.Target, label)
		}
	}

	if len(incoming) > 0 {
		fmt.Println("Incoming relations:")
		for _, r := range incoming {
			label := ""
			if r.Text != "" {
				label = fmt.Sprintf(" (%s)", r.Text)
			}
			fmt.Printf("  <- %s%s\n", r.Source, label)
		}
	}
}

func cmdNodeEdit(id, text string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	nodesFile := filepath.Join(brainPath, NodesFile)
	nodes, err := loadJSONL[Node](nodesFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load nodes: %v\n", err)
		os.Exit(1)
	}

	node := findNodeByID(nodes, id)
	if node == nil {
		fmt.Fprintf(os.Stderr, "Node '%s' not found.\n", id)
		os.Exit(1)
	}

	oldText := node.Text
	node.Text = text
	node.UpdatedAt = nowISO()

	if err := saveJSONL(nodesFile, nodes); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save nodes: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated node: %s\n", node.ID)
	fmt.Printf("  was: %s\n", oldText)
	fmt.Printf("  now: %s\n", node.Text)
}

func cmdNodeDelete(id string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	nodesFile := filepath.Join(brainPath, NodesFile)
	relationsFile := filepath.Join(brainPath, RelationsFile)

	nodes, err := loadJSONL[Node](nodesFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load nodes: %v\n", err)
		os.Exit(1)
	}

	node := findNodeByID(nodes, id)
	if node == nil {
		fmt.Fprintf(os.Stderr, "Node '%s' not found.\n", id)
		os.Exit(1)
	}

	nodeID := node.ID

	// Remove node
	var newNodes []Node
	for _, n := range nodes {
		if n.ID != nodeID {
			newNodes = append(newNodes, n)
		}
	}

	if err := saveJSONL(nodesFile, newNodes); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save nodes: %v\n", err)
		os.Exit(1)
	}

	// Remove related relations
	relations, _ := loadJSONL[Relation](relationsFile)
	var newRelations []Relation
	removedCount := 0
	for _, r := range relations {
		if r.Source != nodeID && r.Target != nodeID {
			newRelations = append(newRelations, r)
		} else {
			removedCount++
		}
	}

	saveJSONL(relationsFile, newRelations)

	fmt.Printf("Deleted node: %s\n", nodeID)
	if removedCount > 0 {
		fmt.Printf("Removed %d relation(s)\n", removedCount)
	}
}

// --- Relation commands ---

func handleRelationCommand(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: brain relation <create|list|show|edit|delete> [args]")
		os.Exit(1)
	}

	switch args[0] {
	case "create":
		if len(args) < 3 {
			fmt.Println("Usage: brain relation create <source> <target> [-t text]")
			os.Exit(1)
		}
		// Parse optional -t flag
		text := ""
		for i := 3; i < len(args); i++ {
			if args[i] == "-t" && i+1 < len(args) {
				text = args[i+1]
				break
			}
		}
		cmdRelationCreate(args[1], args[2], text)
	case "list":
		cmdRelationList()
	case "show":
		if len(args) < 2 {
			fmt.Println("Usage: brain relation show <id>")
			os.Exit(1)
		}
		cmdRelationShow(args[1])
	case "edit":
		if len(args) < 3 {
			fmt.Println("Usage: brain relation edit <id> <text>")
			os.Exit(1)
		}
		cmdRelationEdit(args[1], strings.Join(args[2:], " "))
	case "delete":
		if len(args) < 2 {
			fmt.Println("Usage: brain relation delete <id>")
			os.Exit(1)
		}
		cmdRelationDelete(args[1])
	default:
		fmt.Fprintf(os.Stderr, "Unknown relation command: %s\n", args[0])
		os.Exit(1)
	}
}

func cmdRelationCreate(sourceID, targetID, text string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	nodes, err := loadJSONL[Node](filepath.Join(brainPath, NodesFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load nodes: %v\n", err)
		os.Exit(1)
	}

	source := findNodeByID(nodes, sourceID)
	if source == nil {
		fmt.Fprintf(os.Stderr, "Source node '%s' not found.\n", sourceID)
		os.Exit(1)
	}

	target := findNodeByID(nodes, targetID)
	if target == nil {
		fmt.Fprintf(os.Stderr, "Target node '%s' not found.\n", targetID)
		os.Exit(1)
	}

	relation := Relation{
		ID:        generateID("r"),
		Source:    source.ID,
		Target:    target.ID,
		Text:      text,
		CreatedAt: nowISO(),
	}

	relationsFile := filepath.Join(brainPath, RelationsFile)
	if err := appendJSONL(relationsFile, relation); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create relation: %v\n", err)
		os.Exit(1)
	}

	label := ""
	if text != "" {
		label = fmt.Sprintf(" (%s)", text)
	}
	fmt.Printf("Created relation: %s\n", relation.ID)
	fmt.Printf("  %s -> %s%s\n", source.ID, target.ID, label)
}

func cmdRelationList() {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	relations, err := loadJSONL[Relation](filepath.Join(brainPath, RelationsFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load relations: %v\n", err)
		os.Exit(1)
	}

	if len(relations) == 0 {
		fmt.Println("No relations found.")
		return
	}

	for _, r := range relations {
		label := ""
		if r.Text != "" {
			label = fmt.Sprintf(" (%s)", r.Text)
		}
		fmt.Printf("%s: %s -> %s%s\n", r.ID, r.Source, r.Target, label)
	}
}

func cmdRelationShow(id string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	relations, err := loadJSONL[Relation](filepath.Join(brainPath, RelationsFile))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load relations: %v\n", err)
		os.Exit(1)
	}

	relation := findRelationByID(relations, id)
	if relation == nil {
		fmt.Fprintf(os.Stderr, "Relation '%s' not found.\n", id)
		os.Exit(1)
	}

	fmt.Printf("ID:         %s\n", relation.ID)
	fmt.Printf("Source:     %s\n", relation.Source)
	fmt.Printf("Target:     %s\n", relation.Target)
	if relation.Text != "" {
		fmt.Printf("Text:       %s\n", relation.Text)
	}
	fmt.Printf("Created:    %s\n", relation.CreatedAt)
	if relation.UpdatedAt != "" {
		fmt.Printf("Updated:    %s\n", relation.UpdatedAt)
	}
}

func cmdRelationEdit(id, text string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	relationsFile := filepath.Join(brainPath, RelationsFile)
	relations, err := loadJSONL[Relation](relationsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load relations: %v\n", err)
		os.Exit(1)
	}

	relation := findRelationByID(relations, id)
	if relation == nil {
		fmt.Fprintf(os.Stderr, "Relation '%s' not found.\n", id)
		os.Exit(1)
	}

	oldText := relation.Text
	relation.Text = text
	relation.UpdatedAt = nowISO()

	if err := saveJSONL(relationsFile, relations); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save relations: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Updated relation: %s\n", relation.ID)
	fmt.Printf("  was: %s\n", oldText)
	fmt.Printf("  now: %s\n", relation.Text)
}

func cmdRelationDelete(id string) {
	brainPath, err := getBrainPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	relationsFile := filepath.Join(brainPath, RelationsFile)
	relations, err := loadJSONL[Relation](relationsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load relations: %v\n", err)
		os.Exit(1)
	}

	relation := findRelationByID(relations, id)
	if relation == nil {
		fmt.Fprintf(os.Stderr, "Relation '%s' not found.\n", id)
		os.Exit(1)
	}

	relationID := relation.ID

	var newRelations []Relation
	for _, r := range relations {
		if r.ID != relationID {
			newRelations = append(newRelations, r)
		}
	}

	if err := saveJSONL(relationsFile, newRelations); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save relations: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Deleted relation: %s\n", relationID)
}
