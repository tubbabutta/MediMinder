(() => {
  const search = document.getElementById("med-search");
  const filter = document.getElementById("med-filter");
  const table = document.getElementById("meds-table");
  const empty = document.getElementById("meds-empty");
  if (!search || !filter || !table) return;

  const rows = Array.from(table.querySelectorAll("tbody tr[data-name]"));

  function apply() {
    const q = search.value.trim().toLowerCase();
    const mode = filter.value;
    let shown = 0;
    for (const row of rows) {
      const active = row.getAttribute("data-active") === "1";
      const hay = [
        row.getAttribute("data-name") || "",
        row.getAttribute("data-dose") || "",
        row.getAttribute("data-purpose") || "",
      ].join(" ").toLowerCase();
      const statusOk =
        mode === "all" ||
        (mode === "active" && active) ||
        (mode === "stopped" && !active);
      const textOk = !q || hay.includes(q);
      const ok = statusOk && textOk;
      row.hidden = !ok;
      if (ok) shown += 1;
    }
    if (empty) empty.hidden = shown !== 0 || rows.length === 0;
  }

  search.addEventListener("input", apply);
  filter.addEventListener("change", apply);
  apply();
})();
