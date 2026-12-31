(function (root) {
    const escapeHTML = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
    function scalar(kind, input) {
        const text = input.trim();
        if (kind === 'string') return input;
        if (kind === 'bool') {
            if (!/^(true|false|1|0)$/i.test(text)) throw new Error('Boolean must be true or false.');
            return /^(true|1)$/i.test(text);
        }
        if (kind === 'int') {
            if (!/^-?\d+$/.test(text) || !Number.isSafeInteger(Number(text))) throw new Error('Enter a whole number within the browser’s safe integer range.');
            return Number(text);
        }
        if (kind === 'float') {
            if (!/^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i.test(text) || !Number.isFinite(Number(text))) throw new Error('Enter a finite number.');
            return Number(text);
        }
        throw new Error('Unsupported value type.');
    }
    async function readNDJSON(response, onEvent) {
        if (!response.body) throw new Error('This browser cannot stream scan progress.');
        const reader = response.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '', complete = false;
        const consume = line => {
            if (!line.trim()) return;
            const event = JSON.parse(line);
            if (event.type === 'error') throw new Error(event.error || 'Scan failed.');
            if (event.type === 'complete') complete = true;
            onEvent(event);
        };
        try {
            while (true) {
                const {value, done} = await reader.read();
                buffer += decoder.decode(value, {stream: !done});
                if (buffer.length > 1024 * 1024) throw new Error('Scan response exceeded its limit.');
                let index;
                while ((index = buffer.indexOf('\n')) >= 0) { consume(buffer.slice(0, index)); buffer = buffer.slice(index + 1); }
                if (done) break;
            }
            consume(buffer);
            if (!complete) throw new Error('Scan ended before completion. Please scan again.');
        } finally { await reader.cancel().catch(() => {}); reader.releaseLock(); }
    }
    function matches(t, f) {
        return (!f.category || t.category === f.category) && (!f.risk || t.riskLevel === f.risk)
            && (!f.support || t.available === (f.support === 'yes'))
            && (!f.tested || t.lastTested === f.tested || t.lastTested.startsWith(f.tested + '.'))
            && t.metadata.restart.toLowerCase().includes(f.restart.toLowerCase())
            && [t.id,t.name,t.description,t.metadata.preference].join(' ').toLowerCase().includes(f.query.toLowerCase());
    }
    const api = {matches, escapeHTML, scalar, readNDJSON};
    root.ADSView = api;
    if (typeof module !== 'undefined') module.exports = api;
})(globalThis);
