import type { Budget } from './types';

/** A budget with its children and the figures rolled up over its subtree. */
export interface BudgetNode {
	budget: Budget;
	children: BudgetNode[];
	depth: number;
	/** Own limit plus the totals of all descendants. */
	totalLimitCents: number;
	/** Own balance plus the totals of all descendants. */
	totalBalanceCents: number;
}

// The user's own order first (set by drag and drop), then the name.
const byOrder = (a: BudgetNode, b: BudgetNode) =>
	(a.budget.sortOrder ?? 0) - (b.budget.sortOrder ?? 0) ||
	a.budget.name.localeCompare(b.budget.name, undefined, { sensitivity: 'base' });

/**
 * Builds the budget forest, siblings in the user's order. A budget whose parent is
 * missing (not loaded, or a cycle the backend should have refused) is shown at
 * the top level, so nothing disappears from the list.
 */
export function buildBudgetTree(budgets: Budget[]): BudgetNode[] {
	const ids = new Set(budgets.map((b) => b.id));
	const childrenOf = new Map<number | null, Budget[]>();
	for (const b of budgets) {
		const parent = b.parentId != null && ids.has(b.parentId) ? b.parentId : null;
		childrenOf.set(parent, [...(childrenOf.get(parent) ?? []), b]);
	}

	const seen = new Set<number>();
	function build(budget: Budget, depth: number): BudgetNode {
		seen.add(budget.id);
		const children = (childrenOf.get(budget.id) ?? [])
			.filter((c) => !seen.has(c.id))
			.map((c) => build(c, depth + 1))
			.sort(byOrder);
		return {
			budget,
			children,
			depth,
			totalLimitCents: children.reduce((sum, c) => sum + c.totalLimitCents, budget.limitCents),
			totalBalanceCents: children.reduce((sum, c) => sum + c.totalBalanceCents, budget.balanceCents)
		};
	}

	const roots = (childrenOf.get(null) ?? []).map((b) => build(b, 0));
	// Budgets only reachable through a cycle: break it by showing them as roots.
	for (const b of budgets) if (!seen.has(b.id)) roots.push(build(b, 0));
	return roots.sort(byOrder);
}

/** The list of nodes, roots or a parent's children, that holds the budget. */
export function siblingsOf(nodes: BudgetNode[], id: number): BudgetNode[] | undefined {
	if (nodes.some((n) => n.budget.id === id)) return nodes;
	for (const n of nodes) {
		const found = siblingsOf(n.children, id);
		if (found) return found;
	}
	return undefined;
}

/** Depth-first list of nodes, skipping the subtrees of collapsed ids. */
export function flattenBudgetTree(
	nodes: BudgetNode[],
	collapsed: ReadonlySet<number> = new Set()
): BudgetNode[] {
	const out: BudgetNode[] = [];
	const walk = (list: BudgetNode[]) => {
		for (const node of list) {
			out.push(node);
			if (!collapsed.has(node.budget.id)) walk(node.children);
		}
	};
	walk(nodes);
	return out;
}

/** Ids of the budget and all its descendants: none of them can become its parent. */
export function subtreeIds(nodes: BudgetNode[], id: number): Set<number> {
	const ids = new Set<number>();
	const collect = (node: BudgetNode) => {
		ids.add(node.budget.id);
		node.children.forEach(collect);
	};
	const find = (list: BudgetNode[]): boolean =>
		list.some((n) => (n.budget.id === id ? (collect(n), true) : find(n.children)));
	find(nodes);
	return ids;
}
