#!/usr/bin/env python3
"""
brain - A CLI tool for creating graph nodes and relations.
Data is stored in JSONL format for git-friendly collaboration.
"""

import argparse
import json
import os
import sys
from datetime import datetime, timezone
from pathlib import Path
import uuid


VERSION = "0.1.0"
BRAIN_DIR = ".brain"
NODES_FILE = "nodes.jsonl"
RELATIONS_FILE = "relations.jsonl"


def get_brain_path():
    """Find .brain directory in current or parent directories."""
    current = Path.cwd()
    while current != current.parent:
        brain_path = current / BRAIN_DIR
        if brain_path.exists():
            return brain_path
        current = current.parent
    return None


def ensure_brain_dir():
    """Ensure .brain directory exists, return its path."""
    brain_path = get_brain_path()
    if brain_path is None:
        brain_path = Path.cwd() / BRAIN_DIR
        brain_path.mkdir(exist_ok=True)
    return brain_path


def generate_id(prefix):
    """Generate a short unique ID."""
    return f"{prefix}-{uuid.uuid4().hex[:8]}"


def now_iso():
    """Return current UTC timestamp in ISO format."""
    return datetime.now(timezone.utc).isoformat()


def load_jsonl(filepath):
    """Load all records from a JSONL file."""
    if not filepath.exists():
        return []
    records = []
    with open(filepath, "r") as f:
        for line in f:
            line = line.strip()
            if line:
                records.append(json.loads(line))
    return records


def append_jsonl(filepath, record):
    """Append a single record to a JSONL file."""
    with open(filepath, "a") as f:
        f.write(json.dumps(record) + "\n")


def save_jsonl(filepath, records):
    """Save all records to a JSONL file (overwrite)."""
    with open(filepath, "w") as f:
        for record in records:
            f.write(json.dumps(record) + "\n")


def find_by_id(records, id_value):
    """Find a record by ID (supports partial matching)."""
    # Exact match first
    for r in records:
        if r["id"] == id_value:
            return r
    # Partial match
    matches = [r for r in records if id_value in r["id"]]
    if len(matches) == 1:
        return matches[0]
    if len(matches) > 1:
        print(f"Ambiguous ID '{id_value}', matches: {[r['id'] for r in matches]}", file=sys.stderr)
        return None
    return None


# --- Node Commands ---

def cmd_node_create(args):
    """Create a new node."""
    brain_path = ensure_brain_dir()
    nodes_file = brain_path / NODES_FILE

    node = {
        "id": generate_id("n"),
        "text": args.text,
        "created_at": now_iso(),
    }

    append_jsonl(nodes_file, node)
    print(f"Created node: {node['id']}")
    print(f"  text: {node['text']}")


def cmd_node_list(args):
    """List all nodes."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found. Run 'brain init' first.", file=sys.stderr)
        return 1

    nodes = load_jsonl(brain_path / NODES_FILE)

    if not nodes:
        print("No nodes found.")
        return

    for node in nodes:
        print(f"{node['id']}: {node['text']}")


def cmd_node_show(args):
    """Show details of a specific node."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    nodes = load_jsonl(brain_path / NODES_FILE)
    node = find_by_id(nodes, args.id)

    if node is None:
        print(f"Node '{args.id}' not found.", file=sys.stderr)
        return 1

    print(f"ID:         {node['id']}")
    print(f"Text:       {node['text']}")
    print(f"Created:    {node['created_at']}")

    # Show relations involving this node
    relations = load_jsonl(brain_path / RELATIONS_FILE)
    outgoing = [r for r in relations if r["source"] == node["id"]]
    incoming = [r for r in relations if r["target"] == node["id"]]

    if outgoing:
        print(f"Outgoing relations:")
        for r in outgoing:
            label = f" ({r['text']})" if r.get("text") else ""
            print(f"  -> {r['target']}{label}")

    if incoming:
        print(f"Incoming relations:")
        for r in incoming:
            label = f" ({r['text']})" if r.get("text") else ""
            print(f"  <- {r['source']}{label}")


def cmd_node_edit(args):
    """Edit a node's text."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    nodes_file = brain_path / NODES_FILE
    nodes = load_jsonl(nodes_file)
    node = find_by_id(nodes, args.id)

    if node is None:
        print(f"Node '{args.id}' not found.", file=sys.stderr)
        return 1

    old_text = node["text"]
    node["text"] = args.text
    node["updated_at"] = now_iso()

    save_jsonl(nodes_file, nodes)

    print(f"Updated node: {node['id']}")
    print(f"  was: {old_text}")
    print(f"  now: {node['text']}")


def cmd_node_delete(args):
    """Delete a node and its relations."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    nodes_file = brain_path / NODES_FILE
    relations_file = brain_path / RELATIONS_FILE

    nodes = load_jsonl(nodes_file)
    node = find_by_id(nodes, args.id)

    if node is None:
        print(f"Node '{args.id}' not found.", file=sys.stderr)
        return 1

    # Remove node
    nodes = [n for n in nodes if n["id"] != node["id"]]
    save_jsonl(nodes_file, nodes)

    # Remove related relations
    relations = load_jsonl(relations_file)
    original_count = len(relations)
    relations = [r for r in relations if r["source"] != node["id"] and r["target"] != node["id"]]
    removed_relations = original_count - len(relations)
    save_jsonl(relations_file, relations)

    print(f"Deleted node: {node['id']}")
    if removed_relations > 0:
        print(f"Removed {removed_relations} relation(s)")


# --- Relation Commands ---

def cmd_relation_create(args):
    """Create a new relation between two nodes."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found. Run 'brain init' first.", file=sys.stderr)
        return 1

    nodes = load_jsonl(brain_path / NODES_FILE)

    source = find_by_id(nodes, args.source)
    if source is None:
        print(f"Source node '{args.source}' not found.", file=sys.stderr)
        return 1

    target = find_by_id(nodes, args.target)
    if target is None:
        print(f"Target node '{args.target}' not found.", file=sys.stderr)
        return 1

    relation = {
        "id": generate_id("r"),
        "source": source["id"],
        "target": target["id"],
        "created_at": now_iso(),
    }

    if args.text:
        relation["text"] = args.text

    append_jsonl(brain_path / RELATIONS_FILE, relation)

    label = f" ({relation['text']})" if relation.get("text") else ""
    print(f"Created relation: {relation['id']}")
    print(f"  {source['id']} -> {target['id']}{label}")


def cmd_relation_list(args):
    """List all relations."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    relations = load_jsonl(brain_path / RELATIONS_FILE)

    if not relations:
        print("No relations found.")
        return

    for rel in relations:
        label = f" ({rel['text']})" if rel.get("text") else ""
        print(f"{rel['id']}: {rel['source']} -> {rel['target']}{label}")


def cmd_relation_show(args):
    """Show details of a specific relation."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    relations = load_jsonl(brain_path / RELATIONS_FILE)
    relation = find_by_id(relations, args.id)

    if relation is None:
        print(f"Relation '{args.id}' not found.", file=sys.stderr)
        return 1

    print(f"ID:         {relation['id']}")
    print(f"Source:     {relation['source']}")
    print(f"Target:     {relation['target']}")
    if relation.get("text"):
        print(f"Text:       {relation['text']}")
    print(f"Created:    {relation['created_at']}")


def cmd_relation_edit(args):
    """Edit a relation's text."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    relations_file = brain_path / RELATIONS_FILE
    relations = load_jsonl(relations_file)
    relation = find_by_id(relations, args.id)

    if relation is None:
        print(f"Relation '{args.id}' not found.", file=sys.stderr)
        return 1

    old_text = relation.get("text", "")
    relation["text"] = args.text
    relation["updated_at"] = now_iso()

    save_jsonl(relations_file, relations)

    print(f"Updated relation: {relation['id']}")
    print(f"  was: {old_text}")
    print(f"  now: {relation['text']}")


def cmd_relation_delete(args):
    """Delete a relation."""
    brain_path = get_brain_path()
    if brain_path is None:
        print("No .brain directory found.", file=sys.stderr)
        return 1

    relations_file = brain_path / RELATIONS_FILE
    relations = load_jsonl(relations_file)
    relation = find_by_id(relations, args.id)

    if relation is None:
        print(f"Relation '{args.id}' not found.", file=sys.stderr)
        return 1

    relations = [r for r in relations if r["id"] != relation["id"]]
    save_jsonl(relations_file, relations)

    print(f"Deleted relation: {relation['id']}")


# --- Init Command ---

def cmd_init(args):
    """Initialize a new .brain directory."""
    brain_path = Path.cwd() / BRAIN_DIR

    if brain_path.exists():
        print(f".brain directory already exists at {brain_path}")
        return

    brain_path.mkdir()
    (brain_path / NODES_FILE).touch()
    (brain_path / RELATIONS_FILE).touch()

    print(f"Initialized .brain directory at {brain_path}")
    print("You can now create nodes with: brain node create \"your text\"")


# --- Version Command ---

def cmd_version(args):
    """Show version information."""
    print(f"brain {VERSION}")


# --- Help Command ---

def cmd_help(args):
    """Show help information."""
    print(f"""brain {VERSION} - A CLI tool for graph nodes and relations

USAGE:
    brain <command> [args]

COMMANDS:
    init                    Initialize .brain directory in current project
    node create <text>      Create a new node with the given text
    node list               List all nodes
    node show <id>          Show details of a node
    node edit <id> <text>   Edit a node's text (overwrites)
    node delete <id>        Delete a node and its relations
    note                    Alias for 'node'
    relation create <src> <tgt> [-t text]
                            Create a relation from source to target
    relation list           List all relations
    relation show <id>      Show details of a relation
    relation edit <id> <text>  Edit a relation's text (overwrites)
    relation delete <id>    Delete a relation
    version                 Show version
    help                    Show this help

EXAMPLES:
    brain init
    brain node create "My first idea"
    brain note create "Same as node"
    brain relation create n-abc123 n-def456 -t "leads to"
    brain node show n-abc

STORAGE:
    Data is stored in .brain/ as JSONL files (git-friendly).
""")


# --- Main ---

def main():
    parser = argparse.ArgumentParser(
        prog="brain",
        description="A CLI tool for creating graph nodes and relations.",
    )
    subparsers = parser.add_subparsers(dest="command", help="Commands")

    # init
    init_parser = subparsers.add_parser("init", help="Initialize .brain directory")
    init_parser.set_defaults(func=cmd_init)

    # version
    version_parser = subparsers.add_parser("version", help="Show version")
    version_parser.set_defaults(func=cmd_version)

    # help
    help_parser = subparsers.add_parser("help", help="Show help")
    help_parser.set_defaults(func=cmd_help)

    # Helper to set up node/note subcommands
    def setup_node_commands(node_parser):
        node_subparsers = node_parser.add_subparsers(dest="node_command")

        # create
        node_create = node_subparsers.add_parser("create", help="Create a new node")
        node_create.add_argument("text", help="Text content of the node")
        node_create.set_defaults(func=cmd_node_create)

        # list
        node_list = node_subparsers.add_parser("list", help="List all nodes")
        node_list.set_defaults(func=cmd_node_list)

        # show
        node_show = node_subparsers.add_parser("show", help="Show a node")
        node_show.add_argument("id", help="Node ID (or partial ID)")
        node_show.set_defaults(func=cmd_node_show)

        # edit
        node_edit = node_subparsers.add_parser("edit", help="Edit a node's text")
        node_edit.add_argument("id", help="Node ID (or partial ID)")
        node_edit.add_argument("text", help="New text content")
        node_edit.set_defaults(func=cmd_node_edit)

        # delete
        node_delete = node_subparsers.add_parser("delete", help="Delete a node")
        node_delete.add_argument("id", help="Node ID (or partial ID)")
        node_delete.set_defaults(func=cmd_node_delete)

    # node (and note as alias)
    node_parser = subparsers.add_parser("node", help="Node commands")
    setup_node_commands(node_parser)

    note_parser = subparsers.add_parser("note", help="Alias for node commands")
    setup_node_commands(note_parser)

    # relation
    rel_parser = subparsers.add_parser("relation", help="Relation commands")
    rel_subparsers = rel_parser.add_subparsers(dest="rel_command")

    # relation create
    rel_create = rel_subparsers.add_parser("create", help="Create a new relation")
    rel_create.add_argument("source", help="Source node ID")
    rel_create.add_argument("target", help="Target node ID")
    rel_create.add_argument("--text", "-t", help="Relation text/label")
    rel_create.set_defaults(func=cmd_relation_create)

    # relation list
    rel_list = rel_subparsers.add_parser("list", help="List all relations")
    rel_list.set_defaults(func=cmd_relation_list)

    # relation show
    rel_show = rel_subparsers.add_parser("show", help="Show a relation")
    rel_show.add_argument("id", help="Relation ID (or partial ID)")
    rel_show.set_defaults(func=cmd_relation_show)

    # relation edit
    rel_edit = rel_subparsers.add_parser("edit", help="Edit a relation's text")
    rel_edit.add_argument("id", help="Relation ID (or partial ID)")
    rel_edit.add_argument("text", help="New text content")
    rel_edit.set_defaults(func=cmd_relation_edit)

    # relation delete
    rel_delete = rel_subparsers.add_parser("delete", help="Delete a relation")
    rel_delete.add_argument("id", help="Relation ID (or partial ID)")
    rel_delete.set_defaults(func=cmd_relation_delete)

    args = parser.parse_args()

    if args.command is None:
        parser.print_help()
        return

    if hasattr(args, "func"):
        result = args.func(args)
        if result:
            sys.exit(result)
    else:
        parser.print_help()


if __name__ == "__main__":
    main()
