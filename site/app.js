(function () {
  'use strict';

  var root = document.documentElement;

  // ---------- theme ----------
  var THEME_KEY = 'panelkit-theme';
  var themeBtn = document.getElementById('themeBtn');
  function applyTheme(theme) {
    root.setAttribute('data-theme', theme);
    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', theme === 'dark' ? '#0b1120' : '#ffffff');
    try { localStorage.setItem(THEME_KEY, theme); } catch (e) {}
  }
  var saved = null;
  try { saved = localStorage.getItem(THEME_KEY); } catch (e) {}
  if (saved === 'dark' || saved === 'light') {
    applyTheme(saved);
  } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    applyTheme('dark');
  }
  if (themeBtn) {
    themeBtn.addEventListener('click', function () {
      applyTheme(root.getAttribute('data-theme') === 'dark' ? 'light' : 'dark');
    });
  }

  // ---------- mobile sidebar ----------
  var menuBtn = document.getElementById('menuBtn');
  var sidebar = document.getElementById('sidebar');
  var scrim = document.getElementById('scrim');
  function setSidebar(open) {
    if (!sidebar || !menuBtn || !scrim) return;
    sidebar.classList.toggle('open', open);
    scrim.classList.toggle('show', open);
    menuBtn.setAttribute('aria-expanded', String(open));
  }
  if (menuBtn) {
    menuBtn.addEventListener('click', function () {
      setSidebar(!sidebar.classList.contains('open'));
    });
  }
  if (scrim) scrim.addEventListener('click', function () { setSidebar(false); });
  if (sidebar) {
    sidebar.querySelectorAll('a').forEach(function (link) {
      link.addEventListener('click', function () { setSidebar(false); });
    });
  }

  // ---------- copy buttons ----------
  function legacyCopy(text) {
    return new Promise(function (resolve, reject) {
      var area = document.createElement('textarea');
      area.value = text;
      area.setAttribute('readonly', '');
      area.style.position = 'fixed';
      area.style.top = '-9999px';
      area.style.opacity = '0';
      document.body.appendChild(area);
      area.focus();
      area.select();
      area.setSelectionRange(0, text.length);
      try {
        document.execCommand('copy') ? resolve() : reject(new Error('copy failed'));
      } catch (err) {
        reject(err);
      } finally {
        document.body.removeChild(area);
      }
    });
  }
  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text).catch(function () {
        return legacyCopy(text);
      });
    }
    return legacyCopy(text);
  }
  document.querySelectorAll('.copy').forEach(function (button) {
    button.addEventListener('click', function () {
      var block = button.closest('.code');
      var code = block ? block.querySelector('code') : null;
      if (!code) return;
      var original = button.textContent;
      copyText(code.innerText)
        .then(function () { button.textContent = 'Tersalin ✓'; })
        .catch(function () { button.textContent = 'Gagal'; })
        .finally(function () {
          setTimeout(function () { button.textContent = original; }, 1500);
        });
    });
  });

  // ---------- tabs ----------
  document.querySelectorAll('[data-tabs]').forEach(function (group) {
    var tabs = Array.prototype.slice.call(group.querySelectorAll('.tab'));
    var panels = Array.prototype.slice.call(group.querySelectorAll('.tab-panel'));
    tabs.forEach(function (tab) {
      tab.addEventListener('click', function () {
        tabs.forEach(function (t) {
          var active = t === tab;
          t.classList.toggle('active', active);
          t.setAttribute('aria-selected', String(active));
        });
        panels.forEach(function (panel) {
          panel.classList.toggle('active', panel.id === tab.getAttribute('data-tab'));
        });
      });
    });
  });

  // ---------- sidebar search ----------
  var search = document.getElementById('search');
  var sideNav = document.getElementById('sideNav');
  if (search && sideNav) {
    var noResult = document.createElement('div');
    noResult.className = 'no-result';
    noResult.textContent = 'Tidak ada bagian yang cocok.';
    sideNav.appendChild(noResult);
    var links = Array.prototype.slice.call(sideNav.querySelectorAll('a'));
    search.addEventListener('input', function () {
      var q = search.value.trim().toLowerCase();
      var visible = 0;
      links.forEach(function (link) {
        var match = q === '' || link.textContent.toLowerCase().indexOf(q) !== -1;
        link.classList.toggle('hidden', !match);
        if (match) visible++;
      });
      sideNav.querySelectorAll('.nav-group').forEach(function (group) {
        group.style.display = q === '' ? '' : 'none';
      });
      noResult.classList.toggle('show', visible === 0);
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === '/' && document.activeElement !== search && !/input|textarea|select/i.test(document.activeElement.tagName)) {
        event.preventDefault();
        search.focus();
      }
      if (event.key === 'Escape' && document.activeElement === search) {
        search.value = '';
        search.dispatchEvent(new Event('input'));
        search.blur();
      }
    });
  }

  // ---------- active section in sidebar ----------
  var navLinks = Array.prototype.slice.call(document.querySelectorAll('.side-nav a[href^="#"]'));
  var linkById = {};
  navLinks.forEach(function (link) { linkById[link.getAttribute('href').slice(1)] = link; });
  if (navLinks.length && 'IntersectionObserver' in window) {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (!entry.isIntersecting) return;
        navLinks.forEach(function (l) { l.classList.remove('active'); });
        var active = linkById[entry.target.id];
        if (active) {
          active.classList.add('active');
          var rect = active.getBoundingClientRect();
          if (rect.top < 80 || rect.bottom > window.innerHeight - 20) {
            active.scrollIntoView({ block: 'nearest' });
          }
        }
      });
    }, { rootMargin: '-15% 0px -75% 0px', threshold: 0 });
    Object.keys(linkById).forEach(function (id) {
      var section = document.getElementById(id);
      if (section) observer.observe(section);
    });
  }
})();
