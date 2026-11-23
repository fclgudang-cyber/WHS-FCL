interface TreeConfigOptions {
  // The name of the children property, defaults to 'children'
  childProps: string;
}

/**
 * @zh_CN Traverse the tree structure and return the specified value from all nodes.
 * @param tree The tree structure array
 * @param getValue Function to get a node value
 * @param options Optional property name used as the children array.
 * @returns An array of the specified values from all nodes
 */
function traverseTreeValues<T, V>(
  tree: T[],
  getValue: (node: T) => V,
  options?: TreeConfigOptions,
): V[] {
  const result: V[] = [];
  const { childProps } = options || {
    childProps: 'children',
  };

  const dfs = (treeNode: T) => {
    const value = getValue(treeNode);
    result.push(value);
    const children = (treeNode as Record<string, any>)?.[childProps];
    if (!children) {
      return;
    }
    if (children.length > 0) {
      for (const child of children) {
        dfs(child);
      }
    }
  };

  for (const treeNode of tree) {
    dfs(treeNode);
  }
  return result.filter(Boolean);
}

/**
 * Filter the nodes of a given tree structure by a condition and return all matching nodes in their original order.
 * @param tree The root node array of the tree structure to filter.
 * @param filter The condition used to match each node.
 * @param options Optional property name used as the children array.
 * @returns An array containing all matching nodes.
 */
function filterTree<T extends Record<string, any>>(
  tree: T[],
  filter: (node: T) => boolean,
  options?: TreeConfigOptions,
): T[] {
  const { childProps } = options || {
    childProps: 'children',
  };

  const _filterTree = (nodes: T[]): T[] => {
    return nodes.filter((node: Record<string, any>) => {
      if (filter(node as T)) {
        if (node[childProps]) {
          node[childProps] = _filterTree(node[childProps]);
        }
        return true;
      }
      return false;
    });
  };

  return _filterTree(tree);
}

/**
 * Remap the nodes of a given tree structure according to a condition
 * @param tree The root node array of the tree structure to filter.
 * @param mapper The condition used to map each node.
 * @param options Optional property name used as the children array.
 */
function mapTree<T, V extends Record<string, any>>(
  tree: T[],
  mapper: (node: T) => V,
  options?: TreeConfigOptions,
): V[] {
  const { childProps } = options || {
    childProps: 'children',
  };
  return tree.map((node) => {
    const mapperNode: Record<string, any> = mapper(node);
    if (mapperNode[childProps]) {
      mapperNode[childProps] = mapTree(mapperNode[childProps], mapper, options);
    }
    return mapperNode as V;
  });
}

export { filterTree, mapTree, traverseTreeValues };
