(function() {
    'use strict';

    // ===== Search =====
    function setupSearch() {
        const searchInput = document.getElementById('nav-search');
        if (!searchInput) return;

        searchInput.addEventListener('input', function(e) {
            const query = e.target.value.toLowerCase().trim();
            const links = document.querySelectorAll('.nav-link');

            links.forEach(function(link) {
                const name = link.getAttribute('data-name') || '';
                const parent = link.closest('.nav-nested');

                if (query === '' || name.includes(query)) {
                    link.classList.remove('hidden');
                    if (parent) parent.classList.remove('hidden');
                } else {
                    link.classList.add('hidden');
                }
            });

            // Show nested containers if any child is visible
            document.querySelectorAll('.nav-nested').forEach(function(nested) {
                const visibleChildren = nested.querySelectorAll('.nav-link:not(.hidden)');
                if (visibleChildren.length > 0) {
                    nested.classList.remove('hidden');
                }
            });
        });
    }

    // ===== Scroll Spy =====
    function setupScrollSpy() {
        const sections = document.querySelectorAll('section[id]');
        const navLinks = document.querySelectorAll('.nav-link');

        function updateActiveNav() {
            const scrollPos = window.scrollY + 100;

            sections.forEach(function(section) {
                const top = section.offsetTop;
                const height = section.offsetHeight;
                const id = section.getAttribute('id');

                if (scrollPos >= top && scrollPos < top + height) {
                    navLinks.forEach(function(link) {
                        link.classList.remove('active');
                        if (link.getAttribute('href') === '#' + id) {
                            link.classList.add('active');
                        }
                    });
                }
            });
        }

        window.addEventListener('scroll', updateActiveNav);
        updateActiveNav();
    }

    // ===== Protocol Tabs =====
    function setupProtocolTabs() {
        document.querySelectorAll('.protocol-tab').forEach(function(tab) {
            tab.addEventListener('click', function() {
                const tabsContainer = tab.parentElement;
                const methodDetails = tabsContainer.parentElement;
                const tabName = tab.getAttribute('data-tab');

                // Update active tab
                tabsContainer.querySelectorAll('.protocol-tab').forEach(function(t) {
                    t.classList.remove('active');
                });
                tab.classList.add('active');

                // Update active content
                methodDetails.querySelectorAll('.protocol-content').forEach(function(content) {
                    content.classList.remove('active');
                });
                const targetContent = methodDetails.querySelector('.protocol-content[data-tab-content="' + tabName + '"]');
                if (targetContent) {
                    targetContent.classList.add('active');
                }
            });
        });
    }

    // ===== Example Toggles =====
    function setupExampleToggles() {
        document.querySelectorAll('.example-toggle').forEach(function(btn) {
            btn.addEventListener('click', function() {
                const targetId = btn.getAttribute('data-toggle-target');
                const block = document.querySelector('.example-block[data-example-id="' + targetId + '"]');
                if (block) {
                    const isCollapsed = block.classList.contains('collapsed');
                    if (isCollapsed) {
                        block.classList.remove('collapsed');
                        btn.innerHTML = '<span class="material-symbols-rounded">expand_more</span>Hide';
                    } else {
                        block.classList.add('collapsed');
                        btn.innerHTML = '<span class="material-symbols-rounded">expand_more</span>Show';
                    }
                }
            });
        });
    }

    // ===== Copy Buttons =====
    function setupCopyButtons() {
        document.querySelectorAll('.copy-btn').forEach(function(btn) {
            btn.addEventListener('click', function() {
                const targetId = btn.getAttribute('data-copy-target');
                const target = document.getElementById(targetId);
                if (target) {
                    navigator.clipboard.writeText(target.textContent).then(function() {
                        btn.classList.add('copied');
                        const originalHtml = btn.innerHTML;
                        btn.innerHTML = '<span class="material-symbols-rounded">check</span> Copied';
                        setTimeout(function() {
                            btn.classList.remove('copied');
                            btn.innerHTML = originalHtml;
                        }, 2000);
                    });
                }
            });
        });
    }

    // ===== Initialize =====
    document.addEventListener('DOMContentLoaded', function() {
        setupSearch();
        setupScrollSpy();
        setupProtocolTabs();
        setupExampleToggles();
        setupCopyButtons();
    });
})();
