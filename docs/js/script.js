(function () {
  'use strict';

  /* ===== Theme ===== */
  var root = document.documentElement;
  var toggle = document.getElementById('themeToggle');

  var SUN = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/></svg>';
  var MOON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';

  function currentTheme() { return root.getAttribute('data-theme') || 'dark'; }
  function paintToggle() { toggle.innerHTML = currentTheme() === 'light' ? MOON : SUN; }

  var saved = null;
  try { saved = localStorage.getItem('smblens.site.theme'); } catch (e) {}
  if (saved === 'light' || saved === 'dark') {
    root.setAttribute('data-theme', saved);
  } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches) {
    root.setAttribute('data-theme', 'light');
  }
  paintToggle();
  if (window.matchMedia) {
    var mq = window.matchMedia('(prefers-color-scheme: light)');
    var syncSystem = function (e) {
      var current = null;
      try { current = localStorage.getItem('smblens.site.theme'); } catch (err) {}
      if (current === 'light' || current === 'dark') return;
      root.setAttribute('data-theme', e.matches ? 'light' : 'dark');
      paintToggle();
    };
    if (mq.addEventListener) mq.addEventListener('change', syncSystem);
    else if (mq.addListener) mq.addListener(syncSystem);
  }

  toggle.addEventListener('click', function () {
    var next = currentTheme() === 'light' ? 'dark' : 'light';
    root.setAttribute('data-theme', next);
    try { localStorage.setItem('smblens.site.theme', next); } catch (e) {}
    paintToggle();
  });

  /* ===== Scroll reveal ===== */
  var items = document.querySelectorAll('.reveal');
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (e) {
        if (e.isIntersecting) { e.target.classList.add('visible'); io.unobserve(e.target); }
      });
    }, { threshold: 0.12 });
    items.forEach(function (el) { io.observe(el); });
  } else {
    items.forEach(function (el) { el.classList.add('visible'); });
  }
})();