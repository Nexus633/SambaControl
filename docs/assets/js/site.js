(function () {
  "use strict";

  var STORAGE_KEY = "sambacontrol-site-lang";
  var THEME_STORAGE_KEY = "sambacontrol-site-theme";
  var VERSION_STORAGE_KEY = "sambacontrol-docs-version";
  var RELEASE_CACHE_KEY = "sambacontrol-latest-release";

  var effectiveSiteTheme = "light";
  var previewThemeOverride = null;

  function systemSiteTheme() {
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }

  function activeShotTheme() {
    return previewThemeOverride || effectiveSiteTheme;
  }

  function applyLocalizedImages() {
    var d = dict(currentLang);
    var shotTheme = activeShotTheme();
    document.querySelectorAll("img[data-img-de][data-img-en]").forEach(function (img) {
      var themedAttr = currentLang === "en"
        ? (shotTheme === "dark" ? img.dataset.imgEnDark : img.dataset.imgEnLight)
        : (shotTheme === "dark" ? img.dataset.imgDeDark : img.dataset.imgDeLight);
      var fallbackAttr = currentLang === "en" ? img.dataset.imgEn : img.dataset.imgDe;
      var nextSrc = themedAttr || fallbackAttr;
      if (nextSrc && img.getAttribute("src") !== nextSrc) img.setAttribute("src", nextSrc);
      var altKey = img.dataset.altI18n;
      if (altKey && d[altKey] !== undefined) img.setAttribute("alt", d[altKey]);
    });
    document.querySelectorAll("[data-shot-theme-btn]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.dataset.shotThemeBtn === shotTheme ? "true" : "false");
    });
  }

  function applySiteTheme(stored) {
    var meta = document.querySelector('meta[name="color-scheme"]');
    if (stored === "light" || stored === "dark") {
      if (meta) meta.content = stored;
      document.documentElement.dataset.theme = stored;
    } else {
      if (meta) meta.content = "light dark";
      delete document.documentElement.dataset.theme;
    }
    effectiveSiteTheme = (stored === "light" || stored === "dark") ? stored : systemSiteTheme();
    var d = dict(currentLang);
    var label = effectiveSiteTheme === "dark"
      ? (d["theme.switchToLight"] || "Switch to light mode")
      : (d["theme.switchToDark"] || "Switch to dark mode");
    document.querySelectorAll("[data-theme-toggle]").forEach(function (btn) {
      btn.setAttribute("aria-label", label);
      btn.setAttribute("title", label);
    });
    applyLocalizedImages();
  }

  function initThemeToggle() {
    var readStored = function () {
      try {
        var v = localStorage.getItem(THEME_STORAGE_KEY);
        return (v === "light" || v === "dark") ? v : null;
      } catch (_) {
        return null;
      }
    };
    applySiteTheme(readStored());

    document.querySelectorAll("[data-theme-toggle]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var currentStored = readStored();
        var rendered = currentStored || systemSiteTheme();
        var target = rendered === "dark" ? "light" : "dark";
        var nextStored = target === systemSiteTheme() ? null : target;
        previewThemeOverride = null;
        try {
          if (nextStored) localStorage.setItem(THEME_STORAGE_KEY, nextStored);
          else localStorage.removeItem(THEME_STORAGE_KEY);
        } catch (_) { /* ignore storage restrictions */ }
        applySiteTheme(nextStored);
      });
    });

    window.addEventListener("storage", function (event) {
      if (event.key === THEME_STORAGE_KEY) {
        previewThemeOverride = null;
        applySiteTheme(readStored());
      }
    });
  }

  function initShotThemeSwitch() {
    document.querySelectorAll("[data-shot-theme-btn]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var mode = btn.dataset.shotThemeBtn;
        if (mode !== "light" && mode !== "dark") return;
        previewThemeOverride = mode;
        applyLocalizedImages();
      });
    });
    applyLocalizedImages();
  }

  function detectInitialLang() {
    var params = new URLSearchParams(window.location.search);
    var fromUrl = (params.get("lang") || "").toLowerCase();
    if (fromUrl === "de" || fromUrl === "en") return fromUrl;

    try {
      var saved = localStorage.getItem(STORAGE_KEY);
      if (saved === "de" || saved === "en") return saved;
    } catch (_) {
      /* ignore storage restrictions on file:// */
    }

    var nav = (navigator.language || "de").toLowerCase();
    return nav.startsWith("de") ? "de" : "en";
  }

  var currentLang = detectInitialLang();
  var liveReleaseTag = null;

  function fallbackReleaseTag() {
    var cfg = window.SAMBA_DOCS_VERSIONS;
    if (!cfg || !Array.isArray(cfg.versions)) return "v1.0.0";
    var found = cfg.versions.find(function (v) { return v.id === cfg.latest; });
    return (found && found.releaseTag) || "v1.0.0";
  }

  function dict(lang) {
    var all = window.SAMBA_I18N || {};
    return all[lang] || all.de || {};
  }

  function applyLanguage(lang) {
    currentLang = lang === "en" ? "en" : "de";
    var d = dict(currentLang);
    document.documentElement.lang = currentLang;

    var titleKey = document.body.dataset.titleKey;
    if (titleKey && d[titleKey]) document.title = d[titleKey];

    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      var key = el.dataset.i18n;
      if (d[key] !== undefined) {
        var text = d[key];
        if (key === "hero.badge") {
          text = text.replace("{version}", liveReleaseTag || fallbackReleaseTag());
        }
        el.textContent = text;
      }
    });

    document.querySelectorAll("[data-i18n-placeholder]").forEach(function (el) {
      var key = el.dataset.i18nPlaceholder;
      if (d[key] !== undefined) el.setAttribute("placeholder", d[key]);
    });

    document.querySelectorAll("[data-i18n-aria]").forEach(function (el) {
      var key = el.dataset.i18nAria;
      if (d[key] !== undefined) el.setAttribute("aria-label", d[key]);
    });

    applyLocalizedImages();

    document.querySelectorAll("a[data-href-de][data-href-en]").forEach(function (link) {
      var nextHref = currentLang === "en" ? link.dataset.hrefEn : link.dataset.hrefDe;
      if (nextHref && link.getAttribute("href") !== nextHref) link.setAttribute("href", nextHref);
    });

    document.querySelectorAll("[data-lang-btn]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.dataset.langBtn === currentLang ? "true" : "false");
    });

    try {
      localStorage.setItem(STORAGE_KEY, currentLang);
    } catch (_) {
      /* ignore storage restrictions */
    }

    if (typeof window.__sambaRefreshWikiPager === "function") {
      window.__sambaRefreshWikiPager();
    }
    if (typeof window.__sambaRefreshWikiVersion === "function") {
      window.__sambaRefreshWikiVersion();
    }
  }

  function initLanguageSwitch() {
    document.querySelectorAll("[data-lang-btn]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        applyLanguage(btn.dataset.langBtn);
      });
    });
    applyLanguage(currentLang);
  }

  function initNavbar() {
    var header = document.querySelector(".site-header");
    var inner = header && header.querySelector(".header-inner");
    var menu = document.getElementById("site-menu");
    var menuBtn = header && header.querySelector(".menu-button");
    if (!header || !inner || !menu || !menuBtn) return;

    var hasPopover = Object.hasOwn(HTMLElement.prototype, "popover");
    if (!hasPopover) {
      menu.removeAttribute("popover");
      menu.hidden = true;
      menuBtn.addEventListener("click", function () {
        var open = menu.hidden;
        menu.hidden = !open;
        menuBtn.setAttribute("aria-expanded", open ? "true" : "false");
      });
      document.addEventListener("keydown", function (event) {
        if (event.key === "Escape" && !header.classList.contains("is-wide") && !menu.hidden) {
          menu.hidden = true;
          menuBtn.setAttribute("aria-expanded", "false");
          menuBtn.focus();
        }
      });
    }

    var lastWidth = 0;
    function syncLayout() {
      var width = header.getBoundingClientRect().width;
      var wasWide = header.classList.contains("is-wide");
      if (!wasWide && width <= lastWidth) return;
      lastWidth = width;

      var wasOpen = hasPopover && menu.matches(":popover-open");
      header.classList.add("is-measuring", "is-wide");
      if (hasPopover) menu.removeAttribute("popover");
      menu.hidden = false;

      var fits = inner.scrollWidth <= inner.clientWidth + 1;
      header.classList.toggle("is-wide", fits);
      if (hasPopover) {
        if (fits) {
          menu.removeAttribute("popover");
        } else {
          menu.setAttribute("popover", "auto");
          if (wasOpen) {
            try { menu.showPopover(); } catch (_) { /* noop */ }
          }
        }
      } else {
        menu.hidden = !fits;
      }

      requestAnimationFrame(function () {
        header.classList.remove("is-measuring");
      });
    }

    if (typeof ResizeObserver === "function") {
      new ResizeObserver(syncLayout).observe(header);
    } else {
      window.addEventListener("resize", syncLayout);
    }
    syncLayout();

    menu.querySelectorAll("a").forEach(function (link) {
      link.addEventListener("click", function () {
        if (hasPopover && !header.classList.contains("is-wide") && menu.matches(":popover-open")) {
          try { menu.hidePopover(); } catch (_) { /* noop */ }
        } else if (!hasPopover && !header.classList.contains("is-wide")) {
          menu.hidden = true;
        }
      });
    });
  }

  function initTabs() {
    var tablist = document.querySelector('[role="tablist"]');
    if (!tablist) return;
    var tabs = Array.prototype.slice.call(tablist.querySelectorAll('[role="tab"]'));

    function activate(tab) {
      tabs.forEach(function (item) {
        var selected = item === tab;
        item.setAttribute("aria-selected", selected ? "true" : "false");
        var panelId = item.getAttribute("aria-controls");
        var panel = panelId && document.getElementById(panelId);
        if (panel) panel.hidden = !selected;
      });
    }

    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () { activate(tab); });
    });
  }

  function initLightbox() {
    var dialog = document.getElementById("lightbox");
    if (!dialog) return;
    var imgEl = document.getElementById("lightbox-img");
    var titleEl = document.getElementById("lightbox-title");
    var closeBtn = document.getElementById("lightbox-close");

    document.querySelectorAll("[data-lightbox]").forEach(function (trigger) {
      trigger.addEventListener("click", function () {
        var sourceImg = trigger.querySelector("img");
        if (!sourceImg || !imgEl) return;
        imgEl.setAttribute("src", sourceImg.getAttribute("src") || "");
        imgEl.setAttribute("alt", sourceImg.getAttribute("alt") || "");
        if (titleEl) {
          var key = trigger.dataset.titleI18n;
          var d = dict(currentLang);
          titleEl.textContent = (key && d[key]) || sourceImg.getAttribute("alt") || "";
        }
        dialog.showModal();
      });
    });

    if (closeBtn) {
      closeBtn.addEventListener("click", function () { dialog.close(); });
    }

    // Fallback for browsers without native <dialog closedby="any">
    if (!("closedBy" in HTMLDialogElement.prototype)) {
      dialog.addEventListener("click", function (event) {
        if (event.target !== dialog) return;
        var rect = dialog.getBoundingClientRect();
        var inside =
          rect.top <= event.clientY &&
          event.clientY <= rect.top + rect.height &&
          rect.left <= event.clientX &&
          event.clientX <= rect.left + rect.width;
        if (!inside) dialog.close();
      });
    }
  }

  function parseVersionParts(ver) {
    var clean = String(ver || "").replace(/^v/i, "").split(/[^0-9]+/);
    return [parseInt(clean[0] || "0", 10) || 0, parseInt(clean[1] || "0", 10) || 0];
  }

  function compareVersions(a, b) {
    var pa = parseVersionParts(a);
    var pb = parseVersionParts(b);
    if (pa[0] !== pb[0]) return pa[0] < pb[0] ? -1 : 1;
    if (pa[1] !== pb[1]) return pa[1] < pb[1] ? -1 : 1;
    return 0;
  }

  function initWikiVersioning(onVersionApplied) {
    var cfg = window.SAMBA_DOCS_VERSIONS;
    var selectEl = document.getElementById("wiki-version");
    var bannerEl = document.getElementById("wiki-version-banner");
    var bannerTitleEl = document.getElementById("wiki-banner-title");
    var bannerBodyEl = document.getElementById("wiki-banner-body");
    var latestBtn = document.getElementById("wiki-version-latest-btn");
    if (!cfg || !Array.isArray(cfg.versions) || cfg.versions.length === 0) return;

    var versionsList = cfg.versions.slice();
    var liveLatestMinor = null;
    var params = new URLSearchParams(window.location.search);
    var fromUrl = (params.get("v") || "").replace(/^v/i, "");
    var validIds = versionsList.map(function (v) { return v.id; });
    var activeVer = validIds.indexOf(fromUrl) !== -1 ? fromUrl : "";
    var userExplicitlySelected = activeVer !== "";
    if (!activeVer) {
      try {
        var saved = localStorage.getItem(VERSION_STORAGE_KEY);
        if (saved && validIds.indexOf(saved) !== -1) {
          activeVer = saved;
          userExplicitlySelected = true;
        }
      } catch (_) { /* ignore */ }
    }
    if (!activeVer) activeVer = cfg.latest;

    function effectiveLatestId() {
      if (liveLatestMinor && compareVersions(liveLatestMinor, cfg.latest) > 0) {
        return liveLatestMinor;
      }
      return cfg.latest;
    }

    function versionLabel(id) {
      var found = versionsList.find(function (v) { return v.id === id; });
      return found ? found.label : "v" + id + ".x";
    }

    function formatTemplate(str, vars) {
      return String(str || "").replace(/\{(\w+)\}/g, function (_, k) {
        return vars[k] !== undefined ? vars[k] : "";
      });
    }

    function renderVersionUI() {
      var d = dict(currentLang);
      var latestId = effectiveLatestId();
      var latestLabel = versionLabel(latestId);

      if (selectEl) {
        var previousVal = activeVer;
        selectEl.innerHTML = "";
        versionsList.forEach(function (v) {
          var opt = document.createElement("option");
          opt.value = v.id;
          var cmp = compareVersions(v.id, latestId);
          var tag = cmp < 0
            ? (d["wiki.versionOutdatedTag"] || "Veraltet")
            : cmp > 0
              ? (d["wiki.versionUpcomingTag"] || "Vorschau")
              : (d["wiki.versionLatestTag"] || "Aktuell");
          opt.textContent = v.label + " (" + tag + ")";
          selectEl.appendChild(opt);
        });
        selectEl.value = previousVal;
      }

      document.querySelectorAll("[data-min-version], [data-max-version]").forEach(function (el) {
        var minV = el.dataset.minVersion;
        var maxV = el.dataset.maxVersion;
        var show = true;
        if (minV && compareVersions(activeVer, minV) < 0) show = false;
        if (maxV && compareVersions(activeVer, maxV) > 0) show = false;
        el.hidden = !show;
      });

      if (bannerEl && bannerTitleEl && bannerBodyEl && latestBtn) {
        var cmpLatest = compareVersions(activeVer, latestId);
        var vars = { selected: versionLabel(activeVer), latest: latestLabel };
        bannerEl.classList.remove("is-upcoming");
        if (cmpLatest < 0) {
          bannerEl.hidden = false;
          bannerTitleEl.textContent = formatTemplate(d["wiki.bannerOutdatedTitle"], vars);
          bannerBodyEl.textContent = formatTemplate(d["wiki.bannerOutdatedBody"], vars);
          latestBtn.hidden = false;
          latestBtn.textContent = formatTemplate(d["wiki.bannerSwitchLatest"], vars);
        } else if (cmpLatest > 0) {
          bannerEl.hidden = false;
          bannerEl.classList.add("is-upcoming");
          bannerTitleEl.textContent = formatTemplate(d["wiki.bannerUpcomingTitle"], vars);
          bannerBodyEl.textContent = formatTemplate(d["wiki.bannerUpcomingBody"], vars);
          latestBtn.hidden = false;
          latestBtn.textContent = formatTemplate(d["wiki.bannerSwitchLatest"], vars);
        } else {
          bannerEl.hidden = true;
        }
      }

      if (typeof onVersionApplied === "function") onVersionApplied();
    }

    function setVersion(nextVer, persist) {
      if (validIds.indexOf(nextVer) === -1) return;
      activeVer = nextVer;
      if (persist) {
        userExplicitlySelected = true;
        try {
          localStorage.setItem(VERSION_STORAGE_KEY, activeVer);
        } catch (_) { /* ignore */ }
      }
      renderVersionUI();
    }

    if (selectEl) {
      selectEl.addEventListener("change", function () {
        setVersion(selectEl.value, true);
      });
    }
    if (latestBtn) {
      latestBtn.addEventListener("click", function () {
        setVersion(effectiveLatestId(), true);
      });
    }

    window.__sambaRefreshWikiVersion = renderVersionUI;
    window.__sambaSetLiveLatestRelease = function (tag) {
      var parts = parseVersionParts(tag);
      if (parts[0] > 0 || parts[1] > 0) {
        var liveId = parts[0] + "." + parts[1];
        liveLatestMinor = liveId;
        if (validIds.indexOf(liveId) === -1) {
          versionsList.push({
            id: liveId,
            label: "v" + liveId + ".x",
            releaseTag: tag,
            status: "latest"
          });
          versionsList.sort(function (a, b) { return compareVersions(a.id, b.id); });
          validIds = versionsList.map(function (v) { return v.id; });
        }
        if (!userExplicitlySelected && compareVersions(liveId, activeVer) > 0) {
          activeVer = liveId;
        }
        renderVersionUI();
      }
    };

    renderVersionUI();
  }

  function applyLiveReleaseTag(tag) {
    if (!tag) return;
    liveReleaseTag = tag;
    var badge = document.querySelector('[data-i18n="hero.badge"]');
    if (badge) {
      var d = dict(currentLang);
      if (d["hero.badge"]) badge.textContent = d["hero.badge"].replace("{version}", tag);
    }
    var shaCmd = document.querySelector("[data-sha-cmd]");
    if (shaCmd) {
      var cleanVer = String(tag).replace(/^v/i, "");
      shaCmd.textContent = "Get-FileHash .\\SambaControl-" + cleanVer + "-setup.exe -Algorithm SHA256";
    }
    if (typeof window.__sambaSetLiveLatestRelease === "function") {
      window.__sambaSetLiveLatestRelease(tag);
    }
  }

  function initLiveReleaseCheck() {
    if (window.location.protocol !== "http:" && window.location.protocol !== "https:") return;
    var cfg = window.SAMBA_DOCS_VERSIONS;
    if (!cfg || !cfg.repo) return;

    try {
      var cached = sessionStorage.getItem(RELEASE_CACHE_KEY);
      if (cached) {
        applyLiveReleaseTag(cached);
        return;
      }
    } catch (_) { /* ignore */ }

    fetch("https://api.github.com/repos/" + cfg.repo + "/releases/latest", {
      headers: { Accept: "application/vnd.github+json" }
    })
      .then(function (res) { return res.ok ? res.json() : null; })
      .then(function (data) {
        if (!data || !data.tag_name) return;
        try {
          sessionStorage.setItem(RELEASE_CACHE_KEY, data.tag_name);
        } catch (_) { /* ignore */ }
        applyLiveReleaseTag(data.tag_name);
      })
      .catch(function () { /* ignore offline/rate-limit errors */ });
  }

  function visibleArticleText(article) {
    var clone = article.cloneNode(true);
    clone.querySelectorAll("[hidden]").forEach(function (el) { el.remove(); });
    return clone.textContent.toLowerCase();
  }

  function initWikiTools() {
    var searchInput = document.getElementById("wiki-search");
    var wikiMain = document.querySelector(".wiki-main");
    var articles = Array.prototype.slice.call(document.querySelectorAll(".wiki-article"));
    var emptyState = document.getElementById("wiki-empty");
    var navLinks = Array.prototype.slice.call(document.querySelectorAll(".wiki-nav-link"));
    var pager = document.getElementById("wiki-pager");
    var prevBtn = document.getElementById("wiki-prev");
    var nextBtn = document.getElementById("wiki-next");
    if (articles.length === 0) return;

    var articleIds = articles.map(function (a) { return a.id; });
    var initialHash = (window.location.hash || "").replace(/^#/, "");
    var activeId = articleIds.indexOf(initialHash) !== -1 ? initialHash : articleIds[0];

    function navLabelFor(id) {
      var link = document.querySelector('.wiki-nav-link[href="#' + id + '"]');
      return link ? link.textContent.trim() : id;
    }

    function updatePager() {
      if (!pager || !prevBtn || !nextBtn) return;
      var query = searchInput ? searchInput.value.trim() : "";
      if (query !== "") {
        pager.hidden = true;
        return;
      }
      pager.hidden = false;
      var idx = articleIds.indexOf(activeId);
      var d = dict(currentLang);
      if (idx > 0) {
        var prevId = articleIds[idx - 1];
        prevBtn.hidden = false;
        prevBtn.dataset.targetId = prevId;
        prevBtn.textContent = "← " + (d["wiki.prev"] || "Zurück") + ": " + navLabelFor(prevId);
      } else {
        prevBtn.hidden = true;
      }
      if (idx >= 0 && idx < articleIds.length - 1) {
        var nextId = articleIds[idx + 1];
        nextBtn.hidden = false;
        nextBtn.dataset.targetId = nextId;
        nextBtn.textContent = (d["wiki.next"] || "Weiter") + ": " + navLabelFor(nextId) + " →";
      } else {
        nextBtn.hidden = true;
      }
    }
    window.__sambaRefreshWikiPager = updatePager;

    function showArticle(id, shouldScroll) {
      if (articleIds.indexOf(id) === -1) id = articleIds[0];
      activeId = id;
      if (wikiMain) wikiMain.classList.remove("is-searching");
      articles.forEach(function (article) {
        article.hidden = article.id !== activeId;
      });
      if (emptyState) emptyState.hidden = true;
      navLinks.forEach(function (link) {
        var active = link.getAttribute("href") === "#" + activeId;
        link.classList.toggle("is-active", active);
        if (active) link.setAttribute("aria-current", "location");
        else link.removeAttribute("aria-current");
      });
      updatePager();
      if (shouldScroll && wikiMain) {
        wikiMain.scrollIntoView({ behavior: "auto", block: "start" });
        window.scrollTo({ top: 0, behavior: "auto" });
      }
    }

    navLinks.forEach(function (link) {
      link.addEventListener("click", function (event) {
        event.preventDefault();
        var id = (link.getAttribute("href") || "").replace(/^#/, "");
        if (searchInput && searchInput.value) {
          searchInput.value = "";
          navLinks.forEach(function (l) {
            if (l.parentElement) l.parentElement.hidden = false;
          });
        }
        try {
          history.replaceState(null, "", "#" + id);
        } catch (_) {
          /* ignore on file:// */
        }
        showArticle(id, true);
      });
    });

    [prevBtn, nextBtn].forEach(function (btn) {
      if (!btn) return;
      btn.addEventListener("click", function () {
        var targetId = btn.dataset.targetId;
        if (!targetId) return;
        try {
          history.replaceState(null, "", "#" + targetId);
        } catch (_) {
          /* ignore on file:// */
        }
        showArticle(targetId, true);
      });
    });

    window.addEventListener("hashchange", function () {
      var id = (window.location.hash || "").replace(/^#/, "");
      if (articleIds.indexOf(id) !== -1) showArticle(id, true);
    });

    function applySearchFilter() {
      if (!searchInput) return;
      var query = searchInput.value.trim().toLowerCase();
      if (!query) {
        navLinks.forEach(function (link) {
          if (link.parentElement) link.parentElement.hidden = false;
        });
        showArticle(activeId, false);
        return;
      }
      if (wikiMain) wikiMain.classList.add("is-searching");
      var visibleCount = 0;
      articles.forEach(function (article) {
        var match = visibleArticleText(article).indexOf(query) !== -1;
        article.hidden = !match;
        if (match) visibleCount++;
        var link = document.querySelector('.wiki-nav-link[href="#' + article.id + '"]');
        if (link && link.parentElement) link.parentElement.hidden = !match;
      });
      if (emptyState) emptyState.hidden = visibleCount > 0;
      updatePager();
    }

    initWikiVersioning(applySearchFilter);

    if (searchInput) {
      searchInput.addEventListener("input", applySearchFilter);
    }

    showArticle(activeId, false);

    document.querySelectorAll("[data-copy-target]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var target = document.getElementById(btn.dataset.copyTarget);
        if (!target || !navigator.clipboard) return;
        navigator.clipboard.writeText(target.textContent.trim()).then(function () {
          var d = dict(currentLang);
          btn.textContent = d["wiki.copied"] || "Copied";
          setTimeout(function () {
            btn.textContent = d["wiki.copy"] || "Copy";
          }, 1600);
        }).catch(function () { /* ignore clipboard failure */ });
      });
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    initLanguageSwitch();
    initThemeToggle();
    initShotThemeSwitch();
    initNavbar();
    initTabs();
    initLightbox();
    initWikiTools();
    initLiveReleaseCheck();
  });
})();
