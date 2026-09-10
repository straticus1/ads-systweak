document.addEventListener('DOMContentLoaded', async () => {
    const choice = document.getElementById('native-section'), scan = document.getElementById('native-scan');
    const cancel = document.getElementById('native-cancel'), status = document.getElementById('native-status');
    const progress = document.getElementById('native-progress'), results = document.getElementById('native-results');
    let controller;
    try {
        const response = await fetch('/api/native');
        if (!response.ok) throw new Error(await response.text());
        for (const section of await response.json()) { const option = document.createElement('option'); option.value = section.id; option.textContent = section.name; choice.append(option); }
        scan.disabled = false;
    } catch (error) { status.textContent = 'Cannot load diagnostics: ' + error.message; }
    const label = key => key.replace(/([a-z])([A-Z])/g, '$1 $2').replace(/^./, c => c.toUpperCase());
    function render(value, parent) {
        if (Array.isArray(value)) {
            if (!value.length) { const p = document.createElement('p'); p.textContent = 'No entries returned.'; parent.append(p); }
            for (const item of value) { const card = document.createElement('div'); card.className = 'wizard-result'; render(item, card); parent.append(card); }
        } else if (value && typeof value === 'object') {
            const list = document.createElement('dl');
            for (const [key, item] of Object.entries(value)) { const term = document.createElement('dt'); term.textContent = label(key); const detail = document.createElement('dd'); render(item, detail); list.append(term, detail); }
            parent.append(list);
        } else { const text = document.createElement('span'); text.style.whiteSpace = 'pre-wrap'; text.textContent = value === null ? 'Unavailable' : String(value); parent.append(text); }
    }
    cancel.addEventListener('click', () => controller?.abort());
    scan.addEventListener('click', async () => {
        controller = new AbortController(); scan.disabled = true; choice.disabled = true; cancel.disabled = false;
        progress.hidden = false; status.textContent = 'Scanning…'; results.replaceChildren();
        try {
            const response = await ADS.apiFetch('/api/native/' + encodeURIComponent(choice.value), {method: 'POST', signal: controller.signal});
            if (!response.ok) throw new Error(await response.text());
            const result = await response.json(); status.textContent = 'Scan complete — ' + result.status;
            const summary = document.createElement('p'); summary.textContent = result.summary; results.append(summary);
            for (const warning of result.warnings || []) { const p = document.createElement('p'); p.textContent = warning; results.append(p); }
            if (result.data !== undefined) render(result.data, results);
        } catch (error) { status.textContent = error.name === 'AbortError' ? 'Scan canceled.' : 'Scan failed: ' + error.message; }
        finally { controller = null; progress.hidden = true; scan.disabled = false; choice.disabled = false; cancel.disabled = true; }
    });
});
