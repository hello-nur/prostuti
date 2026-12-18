/* Maths and chemistry notation: text between $…$ (inline) or $$…$$ (display) is LaTeX, drawn with the KaTeX copy in
   vendor/katex so it works offline. Chemical formulas use mhchem, as in $\ce{H2O}$. LaTeX that KaTeX cannot read stays
   as the raw text the teacher typed, so a typo never breaks the screen. */
(function () {
  const escape = s => String(s == null ? "" : s).replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const pattern = /(\$\$[^$]+\$\$|\$[^$\n]+\$)/g;

  window.mathHtml = function (text) {
    const s = String(text == null ? "" : text);
    if (s.indexOf("$") < 0 || !window.katex) return escape(s);
    return s.split(pattern).map(part => {
      const display = part.length > 4 && part.slice(0, 2) === "$$" && part.slice(-2) === "$$";
      const inline = !display && part.length > 2 && part[0] === "$" && part[part.length - 1] === "$";
      if (!display && !inline) return escape(part);
      try {
        return window.katex.renderToString(display ? part.slice(2, -2) : part.slice(1, -1), { displayMode: display, throwOnError: true });
      } catch (e) {
        return escape(part);
      }
    }).join("");
  };
})();
