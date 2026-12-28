// Central documentation version registry (offline fallback & feature milestones).
// Online on GitHub Pages, site.js checks GitHub releases/latest automatically and
// dynamically adopts newer releases (even bugfix/maintenance releases like v1.2.0)
// without requiring changes to this file.
window.SAMBA_DOCS_VERSIONS = {
  repo: "Nexus633/SambaControl",
  latest: "1.0",
  versions: [
    { id: "1.0", label: "v1.0.x", releaseTag: "v1.0.0", status: "latest" },
    { id: "1.1", label: "v1.1.x", releaseTag: "v1.1.0", status: "upcoming" }
  ]
};
