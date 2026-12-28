// Apply the saved theme before first paint, so dark mode never flashes white.
try {
  const t = localStorage.getItem("rodeo-theme");
  if (t === "light" || t === "dark") document.documentElement.dataset.theme = t;
} catch { /* storage blocked: follow the system */ }
