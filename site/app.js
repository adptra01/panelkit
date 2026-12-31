(function () {
  'use strict';

  // Mobile navigation toggle.
  var toggle = document.querySelector('.menu-toggle');
  var mobileNav = document.getElementById('mobile-nav');
  if (toggle && mobileNav) {
    toggle.addEventListener('click', function () {
      var open = mobileNav.hasAttribute('hidden');
      if (open) {
        mobileNav.removeAttribute('hidden');
      } else {
        mobileNav.setAttribute('hidden', '');
      }
      toggle.setAttribute('aria-expanded', String(open));
      toggle.textContent = open ? '✕' : '☰';
    });
    mobileNav.querySelectorAll('a').forEach(function (link) {
      link.addEventListener('click', function () {
        mobileNav.setAttribute('hidden', '');
        toggle.setAttribute('aria-expanded', 'false');
        toggle.textContent = '☰';
      });
    });
  }

  // Copy-to-clipboard buttons with graceful fallback.
  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) {
      return navigator.clipboard.writeText(text);
    }
    return new Promise(function (resolve, reject) {
      var area = document.createElement('textarea');
      area.value = text;
      area.setAttribute('readonly', '');
      area.style.position = 'fixed';
      area.style.opacity = '0';
      document.body.appendChild(area);
      area.select();
      try {
        document.execCommand('copy') ? resolve() : reject(new Error('copy failed'));
      } catch (err) {
        reject(err);
      } finally {
        document.body.removeChild(area);
      }
    });
  }

  document.querySelectorAll('.copy').forEach(function (button) {
    button.addEventListener('click', function () {
      var original = button.textContent;
      copyText(button.getAttribute('data-copy') || '')
        .then(function () {
          button.textContent = 'Tersalin ✓';
        })
        .catch(function () {
          button.textContent = 'Gagal';
        })
        .finally(function () {
          setTimeout(function () {
            button.textContent = original;
          }, 1500);
        });
    });
  });

  // Highlight the active section in the sidebar while scrolling.
  var links = Array.prototype.slice.call(document.querySelectorAll('.sidebar nav a'));
  if (links.length && 'IntersectionObserver' in window) {
    var byId = {};
    links.forEach(function (link) {
      var id = link.getAttribute('href').slice(1);
      byId[id] = link;
    });
    var observer = new IntersectionObserver(
      function (entries) {
        entries.forEach(function (entry) {
          if (!entry.isIntersecting) return;
          links.forEach(function (link) {
            link.style.borderLeftColor = '';
            link.style.color = '';
          });
          var active = byId[entry.target.id];
          if (active) {
            active.style.borderLeftColor = '#5eead4';
            active.style.color = '#e6edf7';
          }
        });
      },
      { rootMargin: '-20% 0px -65% 0px' }
    );
    Object.keys(byId).forEach(function (id) {
      var section = document.getElementById(id);
      if (section) observer.observe(section);
    });
  }
})();
