function buildTree(nodes) {
  const byParent = {};
  nodes.forEach(n => {
    const p = n.Parent || "";
    if (!byParent[p]) byParent[p] = [];
    byParent[p].push(n);
  });
  function render(parentPath, ul, depth) {
    const kids = byParent[parentPath] || [];
    kids.sort((a, b) => a.Path.localeCompare(b.Path));
    kids.forEach(n => {
      const li = document.createElement("li");
      li.className = depth > 0 ? "child" : "";
      const mcount = Object.keys(n.Local || {}).length;
      li.textContent = n.Path + " (" + mcount + " metrics, children=" + (n.ChildCount || 0) + ")";
      ul.appendChild(li);
      const sub = document.createElement("ul");
      li.appendChild(sub);
      render(n.Path, sub, depth + 1);
    });
  }
  const root = document.getElementById("tree");
  root.innerHTML = "";
  const rootNode = nodes.find(n => n.Path === "/" || n.Parent === "");
  const rootPath = rootNode ? rootNode.Path : "/";
  render(rootPath === "/" ? "" : rootPath, root, 0);
  if ((byParent[""] || byParent["/"] || []).length === 0 && rootNode) {
    const li = document.createElement("li");
    li.textContent = rootNode.Path + " (root)";
    root.appendChild(li);
  }
}

async function loadHealth() {
  const h = await fetch("/api/health").then(r => r.json());
  document.getElementById("health").textContent =
    "node=" + h.NodeID + " ok=" + h.OK;
  const s = await fetch("/api/stats").then(r => r.json());
  document.getElementById("stats").textContent =
    "nodes=" + s.NodesTotal + " metrics=" + s.MetricsTotal +
    " rollups=" + s.RollUpCount + " queries=" + s.QueryCount;
}

async function loadNodes() {
  const nodes = await fetch("/api/nodes").then(r => r.json());
  buildTree(nodes);
  return nodes;
}

async function querySubtree() {
  let root = document.getElementById("subtreeRoot").value.trim() || "/";
  if (!root.startsWith("/")) root = "/" + root;
  const path = root === "/" ? "" : root.slice(1);
  const res = await fetch("/api/subtree/" + encodeURIComponent(path)).then(r => r.json());
  document.getElementById("totals").textContent =
    JSON.stringify({ root: res.Root, totals: res.Totals, nodeCount: (res.Nodes || []).length }, null, 2);
}

async function rollupRoot() {
  const rolled = await fetch("/api/rollup/").then(r => r.json());
  document.getElementById("rollupOut").textContent = JSON.stringify(rolled, null, 2);
}

document.getElementById("refresh").onclick = async () => {
  await loadHealth();
  await loadNodes();
};
document.getElementById("querySubtree").onclick = querySubtree;
document.getElementById("rollupRoot").onclick = rollupRoot;

loadHealth();
loadNodes();
