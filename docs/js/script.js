(function () {
  'use strict';

  /* ===== Theme ===== */
  var root = document.documentElement;
  var toggle = document.getElementById('themeToggle');

  var SUN = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>';
  var MOON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';

  function currentTheme() { return root.getAttribute('data-theme') || 'dark'; }
  function paintToggle() {
    if (!toggle) return;
    toggle.innerHTML = currentTheme() === 'light' ? MOON : SUN;
    toggle.setAttribute('aria-label', currentTheme() === 'light' ? 'Switch to dark theme' : 'Switch to light theme');
  }

  function savedTheme() {
    try {
      var v = localStorage.getItem('smblens.site.theme');
      return (v === 'light' || v === 'dark') ? v : null;
    } catch (e) {
      return null;
    }
  }

  var saved = savedTheme();
  if (saved) {
    root.setAttribute('data-theme', saved);
  } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches) {
    root.setAttribute('data-theme', 'light');
  }
  paintToggle();

  if (window.matchMedia) {
    var mq = window.matchMedia('(prefers-color-scheme: light)');
    var syncSystem = function (e) {
      if (savedTheme()) return;
      root.setAttribute('data-theme', e.matches ? 'light' : 'dark');
      paintToggle();
    };
    if (mq.addEventListener) mq.addEventListener('change', syncSystem);
    else if (mq.addListener) mq.addListener(syncSystem);
  }

  if (toggle) {
    toggle.addEventListener('click', function () {
      var next = currentTheme() === 'light' ? 'dark' : 'light';
      root.setAttribute('data-theme', next);
      try { localStorage.setItem('smblens.site.theme', next); } catch (e) {}
      paintToggle();
    });
  }

  /* ===== Scroll reveal ===== */
  var items = document.querySelectorAll('.reveal');
  items.forEach(function (el, i) {
    if (!el.style.getPropertyValue('--delay')) {
      el.style.setProperty('--delay', ((i % 6) * 0.055).toFixed(3) + 's');
    }
  });

  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add('visible');
          io.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: '0px 0px -6% 0px' });
    items.forEach(function (el) { io.observe(el); });
  } else {
    items.forEach(function (el) { el.classList.add('visible'); });
  }

  /* ===== Pointer-follow glow on cards ===== */
  var finePointer = window.matchMedia && window.matchMedia('(hover: hover) and (pointer: fine)').matches;
  var reduceMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (finePointer && !reduceMotion) {
    document.querySelectorAll('.card').forEach(function (card) {
      card.addEventListener('pointermove', function (e) {
        var rect = card.getBoundingClientRect();
        var x = ((e.clientX - rect.left) / rect.width) * 100;
        var y = ((e.clientY - rect.top) / rect.height) * 100;
        card.style.setProperty('--mx', x.toFixed(1) + '%');
        card.style.setProperty('--my', y.toFixed(1) + '%');
      });
    });
  }
})();
