// Gobound Playground - Main Application Logic

(function() {
    'use strict';

    // DOM Elements
    const codeEditor = document.getElementById('code-editor');
    const analyzeBtn = document.getElementById('analyze-btn');
    const statusEl = document.getElementById('status');
    const diagnosticsEl = document.getElementById('diagnostics');
    const examplesListEl = document.getElementById('examples-list');
    const currentFileEl = document.getElementById('current-file');
    const lineNumbersEl = document.getElementById('line-numbers');

    // State
    let wasmReady = false;
    let go = null;
    let currentExample = null;
    let errorLines = new Set();

    // Initialize WASM (optional - falls back to server API)
    async function initWasm() {
        try {
            if (typeof Go === 'undefined') {
                console.log('WASM runtime not available, using server API');
                return;
            }

            go = new Go();
            const result = await WebAssembly.instantiateStreaming(
                fetch('parser.wasm'),
                go.importObject
            );
            go.run(result.instance);
            wasmReady = true;
            console.log('WASM parser initialized');
        } catch (err) {
            console.log('WASM init failed, using server API:', err.message);
        }
    }

    // Load examples list from API
    async function loadExamples() {
        try {
            const response = await fetch('/api/examples');
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}`);
            }
            const examples = await response.json();
            displayExamplesList(examples);
        } catch (err) {
            console.error('Failed to load examples:', err);
            examplesListEl.innerHTML = `<div class="error">Failed to load examples</div>`;
        }
    }

    // Display examples in the sidebar
    function displayExamplesList(examples) {
        if (!examples || examples.length === 0) {
            examplesListEl.innerHTML = `<div class="error">No examples available</div>`;
            return;
        }

        const html = examples.map(ex => `
            <div class="example-item" data-name="${escapeHtml(ex.name)}">
                <div class="example-item-title">${escapeHtml(ex.title)}</div>
                <div class="example-item-desc">${escapeHtml(ex.description || '')}</div>
            </div>
        `).join('');

        examplesListEl.innerHTML = html;

        // Add click handlers
        examplesListEl.querySelectorAll('.example-item').forEach(item => {
            item.addEventListener('click', () => loadExample(item.dataset.name));
        });
    }

    // Load a specific example
    async function loadExample(name) {
        try {
            setStatus('Loading example...', 'loading');

            const response = await fetch(`/api/examples/${encodeURIComponent(name)}`);
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}`);
            }

            const example = await response.json();

            // Update editor
            codeEditor.value = example.code;
            currentFileEl.textContent = example.filename;
            currentExample = name;

            // Update line numbers and clear error highlights
            errorLines.clear();
            updateLineNumbers();

            // Update active state in sidebar
            examplesListEl.querySelectorAll('.example-item').forEach(item => {
                item.classList.toggle('active', item.dataset.name === name);
            });

            // Clear diagnostics
            diagnosticsEl.innerHTML = '';
            setStatus('Example loaded. Click Analyze to check constraints.', '');

            // Focus editor
            codeEditor.focus();
        } catch (err) {
            console.error('Failed to load example:', err);
            setStatus(`Failed to load example: ${err.message}`, 'error');
        }
    }

    // Set status message
    function setStatus(message, type = '') {
        statusEl.textContent = message;
        statusEl.className = type;
    }

    // Analyze code via server API
    async function analyzeViaAPI(code) {
        const filename = currentExample ? `${currentExample}.go` : 'main.go';

        const response = await fetch('/api/analyze', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                code: code,
                filename: filename
            })
        });

        if (!response.ok) {
            throw new Error(`Server error: ${response.status}`);
        }

        return await response.json();
    }

    // Analyze code via WASM (if available)
    function analyzeViaWasm(code) {
        if (!wasmReady || typeof window.analyzeGo !== 'function') {
            return null;
        }

        try {
            const resultJson = window.analyzeGo(code, 'main.go');
            return JSON.parse(resultJson);
        } catch (err) {
            console.error('WASM analysis failed:', err);
            return null;
        }
    }

    // Main analyze function
    async function analyze() {
        const code = codeEditor.value.trim();

        if (!code) {
            setStatus('Please enter some Go code', 'error');
            return;
        }

        // Disable button and show loading state
        analyzeBtn.disabled = true;
        setStatus('Analyzing...', 'loading');
        diagnosticsEl.innerHTML = '';

        try {
            let result;

            // Try WASM first, fall back to API
            if (wasmReady) {
                result = analyzeViaWasm(code);
            }

            if (!result) {
                result = await analyzeViaAPI(code);
            }

            displayDiagnostics(result.diagnostics || []);

            const count = result.diagnostics ? result.diagnostics.length : 0;
            if (count === 0) {
                setStatus('No issues found', 'success');
            } else {
                setStatus(`Found ${count} issue${count !== 1 ? 's' : ''}`, count > 0 ? 'error' : 'success');
            }
        } catch (err) {
            console.error('Analysis failed:', err);
            setStatus(`Error: ${err.message}`, 'error');
            diagnosticsEl.innerHTML = `<div class="diagnostic error">
                <span class="diagnostic-level">Error</span>
                <span class="diagnostic-message">Failed to analyze code: ${escapeHtml(err.message)}</span>
            </div>`;
        } finally {
            analyzeBtn.disabled = false;
        }
    }

    // Display diagnostics in the results panel
    function displayDiagnostics(diagnostics) {
        // Highlight error lines in the gutter
        highlightErrorLines(diagnostics);

        if (!diagnostics || diagnostics.length === 0) {
            diagnosticsEl.innerHTML = '<div class="no-issues">No constraint violations found!</div>';
            return;
        }

        const html = diagnostics.map(diag => {
            const level = (diag.level || diag.severity || 'error').toLowerCase();
            const line = diag.line || diag.position?.line || '?';
            const col = diag.column || diag.position?.column || '';
            const location = col ? `${line}:${col}` : `Line ${line}`;
            const message = diag.message || diag.text || 'Unknown issue';

            return `<div class="diagnostic ${level}" data-line="${line}">
                <span class="diagnostic-location">${escapeHtml(location)}</span>
                <span class="diagnostic-level">${escapeHtml(level)}</span>
                <span class="diagnostic-message">${escapeHtml(message)}</span>
            </div>`;
        }).join('');

        diagnosticsEl.innerHTML = html;
    }

    // Escape HTML to prevent XSS
    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    // Handle keyboard shortcut (Ctrl/Cmd + Enter)
    function handleKeyDown(event) {
        if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
            event.preventDefault();
            analyze();
        }
    }

    // Handle editor changes (clear active example indicator)
    function handleEditorChange() {
        // If user modifies example code, update filename to indicate it's modified
        if (currentExample && currentFileEl.textContent && !currentFileEl.textContent.endsWith(' (modified)')) {
            // Don't add modified indicator immediately, wait for actual changes
        }
        // Update line numbers when content changes
        updateLineNumbers();
    }

    // Update line numbers in the gutter, accounting for wrapped lines
    function updateLineNumbers() {
        const lines = codeEditor.value.split('\n');
        const lineCount = lines.length;

        // Get editor dimensions for wrap calculation
        const computedStyle = window.getComputedStyle(codeEditor);
        const editorWidth = codeEditor.clientWidth - parseFloat(computedStyle.paddingLeft) - parseFloat(computedStyle.paddingRight);
        const fontSize = parseFloat(computedStyle.fontSize);
        const lineHeight = parseFloat(computedStyle.lineHeight);
        const actualLineHeight = isNaN(lineHeight) ? fontSize * 1.5 : lineHeight;

        // Create a hidden element to measure text width
        let measureEl = document.getElementById('line-measure');
        if (!measureEl) {
            measureEl = document.createElement('span');
            measureEl.id = 'line-measure';
            measureEl.style.cssText = `
                position: absolute;
                visibility: hidden;
                white-space: pre;
                font-family: ${computedStyle.fontFamily};
                font-size: ${computedStyle.fontSize};
                tab-size: ${computedStyle.tabSize || 4};
            `;
            document.body.appendChild(measureEl);
        }

        let html = '';
        for (let i = 1; i <= lineCount; i++) {
            const highlighted = errorLines.has(i) ? ' highlighted' : '';

            // Calculate how many visual lines this logical line takes
            measureEl.textContent = lines[i - 1] || ' ';
            const textWidth = measureEl.offsetWidth;
            const wrappedLines = Math.max(1, Math.ceil(textWidth / editorWidth));

            // First line gets the number, wrapped lines get empty spacers
            html += `<span class="line-number${highlighted}">${i}</span>`;
            for (let w = 1; w < wrappedLines; w++) {
                html += `<span class="line-number line-wrap-spacer"></span>`;
            }
        }
        lineNumbersEl.innerHTML = html;
    }

    // Sync scroll position between editor and line numbers
    function syncScroll() {
        lineNumbersEl.scrollTop = codeEditor.scrollTop;
    }

    // Highlight lines with errors
    function highlightErrorLines(diagnostics) {
        errorLines.clear();
        if (diagnostics) {
            diagnostics.forEach(diag => {
                const line = diag.line || diag.position?.line;
                if (line) {
                    errorLines.add(line);
                }
            });
        }
        updateLineNumbers();
    }

    // Scroll editor to a specific line number
    function scrollToLine(lineNumber) {
        // Get computed styles for accurate line height calculation
        const computedStyle = window.getComputedStyle(codeEditor);
        const fontSize = parseFloat(computedStyle.fontSize);
        const lineHeight = parseFloat(computedStyle.lineHeight);

        // Calculate actual line height (lineHeight can be 'normal' or a multiplier)
        const actualLineHeight = isNaN(lineHeight) ? fontSize * 1.5 : lineHeight;

        // Get padding to account for editor padding
        const paddingTop = parseFloat(computedStyle.paddingTop);

        // Calculate scroll position: (lineNumber - 1) to make it 0-indexed
        // Subtract a few lines to show context above the target line
        const contextLines = 3;
        const targetLine = Math.max(0, lineNumber - 1 - contextLines);
        const scrollPosition = targetLine * actualLineHeight;

        // Scroll the editor
        codeEditor.scrollTop = scrollPosition;

        // Also scroll line numbers to match
        syncScroll();

        // Focus the editor
        codeEditor.focus();

        // Try to position cursor at the line (optional, helps user see where they are)
        const lines = codeEditor.value.split('\n');
        let charPosition = 0;
        for (let i = 0; i < lineNumber - 1 && i < lines.length; i++) {
            charPosition += lines[i].length + 1; // +1 for newline
        }
        codeEditor.setSelectionRange(charPosition, charPosition);
    }

    // Handle click on diagnostic to navigate to line
    function handleDiagnosticClick(event) {
        const diagnosticEl = event.target.closest('.diagnostic');
        if (!diagnosticEl) return;

        const line = parseInt(diagnosticEl.dataset.line, 10);
        if (!isNaN(line) && line > 0) {
            scrollToLine(line);
        }
    }

    // Initialize the application
    function init() {
        // Event listeners
        analyzeBtn.addEventListener('click', analyze);
        codeEditor.addEventListener('keydown', handleKeyDown);
        codeEditor.addEventListener('input', handleEditorChange);
        codeEditor.addEventListener('scroll', syncScroll);
        diagnosticsEl.addEventListener('click', handleDiagnosticClick);

        // Recalculate line numbers on resize (for wrap calculation)
        window.addEventListener('resize', debounce(updateLineNumbers, 100));

        // Initialize line numbers
        updateLineNumbers();

        // Initialize WASM (non-blocking)
        initWasm();

        // Load examples list
        loadExamples();

        // Focus the editor
        codeEditor.focus();
    }

    // Debounce utility for resize handler
    function debounce(fn, delay) {
        let timeout;
        return function(...args) {
            clearTimeout(timeout);
            timeout = setTimeout(() => fn.apply(this, args), delay);
        };
    }

    // Start when DOM is ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();
