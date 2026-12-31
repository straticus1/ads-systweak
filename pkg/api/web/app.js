document.addEventListener('DOMContentLoaded', () => {
    const h = ADSView.escapeHTML;
    let csrfTokenPromise = null;

    async function csrfToken() {
        if (!csrfTokenPromise) {
            csrfTokenPromise = fetch('/api/session', { cache: 'no-store' })
                .then(res => {
                    if (!res.ok) throw new Error('Failed to initialize secure session');
                    return res.json();
                })
                .then(session => session.csrfToken);
        }
        return csrfTokenPromise;
    }

    async function apiFetch(url, options = {}) {
        const method = (options.method || 'GET').toUpperCase();
        if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
            const headers = new Headers(options.headers || {});
            headers.set('X-ADS-CSRF', await csrfToken());
            options = { ...options, headers };
        }
        return fetch(url, options);
    }

    const pendingLoads = new Map();
    async function loadJSON(url, section, options = {}) {
        const pane = document.getElementById(section);
        let status = pane?.querySelector('.scan-feedback');
        if (pane && !status) {
            status = document.createElement('div'); status.className = 'scan-feedback';
            status.setAttribute('role', 'status'); status.setAttribute('aria-live', 'polite');
            pane.querySelector('header')?.after(status);
        }
        const count = (pendingLoads.get(section) || 0) + 1; pendingLoads.set(section, count);
        pane?.setAttribute('aria-busy', 'true');
        if (status) { status.replaceChildren(); const bar = document.createElement('progress'); bar.setAttribute('aria-label', 'Loading scan results'); status.append(bar, document.createTextNode(' Scanning…')); }
        try {
            const res = await fetch(url, options);
            if (!res.ok) throw new Error(await res.text());
            const data = await res.json();
            const warnings = JSON.parse(res.headers.get('X-ADS-Scan-Warnings') || '[]');
            if (status) status.textContent = warnings.length ? 'Partial scan: ' + warnings.join(' · ') : 'Scan complete.';
            return data;
        } catch (error) { if (status) status.textContent = 'Scan failed: ' + error.message; throw error; }
        finally { pendingLoads.set(section, pendingLoads.get(section) - 1); if (!pendingLoads.get(section)) pane?.setAttribute('aria-busy', 'false'); }
    }

    // Shared state for new tabs (declared early so tab-switch handler can reference them)
    let autorunsData = [];
    let tcpLiveInterval = null;
    let allProcesses = [];
    const tcpLiveToggle = document.getElementById('tcpview-live');

    // Tab switching
    const navItems = document.querySelectorAll('.nav-item');
    const tabPanes = document.querySelectorAll('.tab-pane');

    navItems.forEach(item => {
        item.addEventListener('click', () => {
            const target = item.dataset.tab;

            navItems.forEach(n => n.classList.remove('active'));
            tabPanes.forEach(t => t.classList.remove('active'));

            item.classList.add('active');
            document.getElementById(`${target}-tab`).classList.add('active');

            if (target === 'defaults' && domainsList.length === 0) {
                loadDomains();
            } else if (target === 'autoruns' && autorunsData.length === 0) {
                loadAutoruns();
            } else if (target === 'tcpview') {
                loadTCPView();
                if (tcpLiveToggle.checked && !tcpLiveInterval) {
                    tcpLiveInterval = setInterval(loadTCPView, 3000);
                }
            } else if (target === 'procexp' && allProcesses.length === 0) {
                loadProcesses();
            } else if (target === 'reliability') {
                loadReliability();
            }

            // Stop tcpview auto-refresh when leaving that tab
            if (target !== 'tcpview') {
                clearInterval(tcpLiveInterval);
                tcpLiveInterval = null;
            }
        });
    });

    // Toast
    function showToast(msg) {
        const toast = document.getElementById('toast');
        toast.textContent = msg;
        toast.classList.add('show');
        setTimeout(() => toast.classList.remove('show'), 3000);
    }

    // --- TWEAKS LOGIC ---
    let allTweaks = [];
    let dangerCapability = null;
    const tweaksList = document.getElementById('tweaks-list');
    const tweakSearch = document.getElementById('tweak-search');
    const dangerLocked = document.getElementById('danger-locked');
    const dangerUnlocked = document.getElementById('danger-unlocked');
    const dangerAcknowledgement = document.getElementById('danger-acknowledgement');
    const dangerPhrase = document.getElementById('danger-phrase');
    const dangerUnlock = document.getElementById('danger-unlock');
    const dangerTweaksList = document.getElementById('danger-tweaks-list');

    async function loadTweaks() {
        try {
            allTweaks = await loadJSON('/api/tweaks', 'tweaks-tab');
            const categories = document.getElementById('filter-category');
            categories.length = 1;
            for (const name of [...new Set(allTweaks.map(t => t.category))].sort()) categories.add(new Option(name, name));
            filterTweaks();
        } catch (e) {
            console.error(e);
            showToast('Failed to load tweaks');
        }
    }

    function renderTweaks(tweaks, target = tweaksList, dangerous = false) {
        target.innerHTML = '';
        tweaks.forEach(t => {
            const card = document.createElement('div');
            card.className = 'tweak-card';
            card.innerHTML = `
                <div class="tweak-header">
                    <div class="tweak-title">${h(t.name)}</div>
                    <div class="tweak-tags">
                        <span class="tweak-category">${h(t.category)}</span>
                        <span class="risk-badge risk-${h(t.riskLevel)}">${h(t.riskLevel)} Risk</span>
                    </div>
                </div>
                <div class="tweak-desc">${h(t.description)}</div>
                <label class="switch">
                    <input type="checkbox" aria-label="${h(t.name)}" id="chk-${h(t.id)}" ${t.applied ? 'checked' : ''}>
                    <span class="slider"></span>
                    <span class="status-lbl">${t.applied ? 'Enabled' : 'Disabled'}</span>
                </label>
            `;
            
            const checkbox = card.querySelector('input[type=checkbox]');
            const lbl = card.querySelector('.status-lbl');
            const compatible = document.createElement('p');
            compatible.className = 'tweak-compatibility';
            compatible.textContent = t.compatibility || 'macOS compatibility unverified';
            card.querySelector('.tweak-desc').after(compatible);
            const details = document.createElement('details');
            const summary = document.createElement('summary');
            summary.textContent = 'macOS compatibility details';
            details.appendChild(summary);
            const metadata = t.metadata || {};
            const explanation = document.createElement('p');
            explanation.textContent = `${metadata.notes || ''} Activation: ${metadata.restart || 'Unknown'}. Reviewed: ${metadata.reviewedOn || 'Not reviewed'}.`;
            explanation.textContent += ' ' + [t.id, metadata.preference, metadata.rollback].filter(Boolean).join(' · ');
            details.appendChild(explanation);
            for (const evidence of metadata.versions || []) {
                const row = document.createElement('p');
                row.textContent = `macOS ${evidence.major}: ${evidence.status} — ${evidence.note}`;
                details.appendChild(row);
            }
            compatible.after(details);
            const known = t.state === 'applied' || t.state === 'off';
            checkbox.disabled = !known;
            if (!known) {
                lbl.textContent = t.state || 'Unknown';
                const problem = document.createElement('p');
                problem.textContent = t.error || 'Current state could not be determined.';
                problem.className = 'tweak-probe-error';
                problem.textContent += ' ' + (t.remediation || '');
                compatible.after(problem);
            }

            
            checkbox.addEventListener('change', async (e) => {
                const action = e.target.checked ? 'apply' : 'revert';

                if (dangerous) {
                    const verb = e.target.checked ? 'apply' : 'revert';
                    const promptMsg = `HIGH RISK: ${verb} “${t.name}”? This may affect system stability, security, privacy, or data.`;
                    if (!confirm(promptMsg)) {
                        e.target.checked = !e.target.checked;
                        return;
                    }
                } else if (e.target.checked && t.riskLevel === 'Medium') {
                    const promptMsg = 'This is a MEDIUM RISK modification. Are you sure you want to proceed?';
                    if (!confirm(promptMsg)) {
                        e.target.checked = false;
                        return;
                    }
                }
                
                lbl.textContent = 'Applying...';
                checkbox.disabled = true;

                try {
                    const headers = dangerous ? { 'X-ADS-Danger-Unlock': dangerCapability } : {};
                    const res = await apiFetch(`/api/tweaks/${encodeURIComponent(t.id)}/${action}`, { method: 'POST', headers });
                    if (dangerous && res.status === 403) {
                        lockDangerZone();
                    }
                    if (!res.ok) throw new Error(await res.text());
                    const [observed] = await res.json();
                    Object.assign(t, observed);
                    checkbox.checked = t.applied;
                    lbl.textContent = ['applied','off'].includes(t.state) ? (t.applied ? 'Enabled' : 'Disabled') : t.state;
                    if (!['applied','off'].includes(t.state) || (action === 'apply' && !t.applied && !metadata.oneShot)) {
                        const warning = document.createElement('p');
                        warning.setAttribute('role', 'alert');
                        warning.textContent = t.error || 'Could not verify the requested change. Refresh before retrying.';
                        compatible.after(warning);
                    } else {
                        showToast(action === 'apply' ? 'Applied successfully' : 'Restored previous setting');
                    }
                } catch (err) {
                    showToast(`Failed: ${err.message}`);
                    e.target.checked = !e.target.checked; // undo UI
                    lbl.textContent = e.target.checked ? 'Enabled' : 'Disabled';
                } finally {
                    checkbox.disabled = !['applied','off'].includes(t.state);
                }
            });

            target.appendChild(card);
        });
    }

    function updateDangerUnlockButton() {
        dangerUnlock.disabled = !dangerAcknowledgement.checked || dangerPhrase.value !== 'I KNOW WHAT I AM DOING';
    }

    function lockDangerZone() {
        dangerCapability = null;
        dangerAcknowledgement.checked = false;
        dangerPhrase.value = '';
        dangerUnlock.disabled = true;
        dangerLocked.hidden = false;
        dangerUnlocked.hidden = true;
        dangerTweaksList.innerHTML = '';
    }

    dangerAcknowledgement.addEventListener('change', updateDangerUnlockButton);
    dangerPhrase.addEventListener('input', updateDangerUnlockButton);
    dangerUnlock.addEventListener('click', async () => {
        dangerUnlock.disabled = true;
        try {
            const unlockResponse = await apiFetch('/api/session/dangerous-unlock', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    acknowledged: dangerAcknowledgement.checked,
                    phrase: dangerPhrase.value
                })
            });
            if (!unlockResponse.ok) throw new Error(await unlockResponse.text());
            const session = await unlockResponse.json();
            dangerCapability = session.capability;

            const listResponse = await apiFetch('/api/tweaks/dangerous', {
                headers: { 'X-ADS-Danger-Unlock': dangerCapability }
            });
            if (!listResponse.ok) throw new Error(await listResponse.text());
            const dangerousTweaks = await listResponse.json();
            dangerPhrase.value = '';
            dangerLocked.hidden = true;
            dangerUnlocked.hidden = false;
            renderTweaks(dangerousTweaks, dangerTweaksList, true);
        } catch (error) {
            lockDangerZone();
            showToast(`Danger Zone remains locked: ${error.message}`);
        }
    });

    function filterTweaks() {
        const value = id => document.getElementById('filter-' + id).value.trim();
        const filters = {query: tweakSearch.value.trim(), category: value('category'), risk: value('risk'),
            support: value('support'), restart: value('restart'), tested: value('tested')};
        const matches = allTweaks.filter(t => ADSView.matches(t, filters));
        document.getElementById('filter-count').textContent = matches.length + ' matches';
        renderTweaks(matches);
    }
    tweakSearch.addEventListener('input', filterTweaks);
    document.getElementById('tweak-filters').addEventListener('input', filterTweaks);

    // --- DEFAULTS LOGIC ---
    let domainsList = [];
    let currentDomain = '';
    let currentKeys = {};
    let domainGeneration = 0;
    let detailGeneration = 0;
    let tcpLoading = false;

    const domainListEl = document.getElementById('domain-list');
    const domainSearch = document.getElementById('domain-search');
    const domainHeader = document.querySelector('#domain-header h3');
    const keysTableBody = document.querySelector('#keys-table tbody');
    const keySearch = document.getElementById('key-search');
    const btnAddKey = document.getElementById('btn-add-key');
    const btnRestoreAll = document.getElementById('btn-restore-all');

    if (btnRestoreAll) btnRestoreAll.addEventListener('click', () => { document.querySelector('[data-tab="recovery"]').click(); });

    // Modal
    const modal = document.getElementById('add-key-modal');
    const modalDomain = document.getElementById('modal-domain');
    const modalKey = document.getElementById('modal-key');
    const modalType = document.getElementById('modal-type');
    const modalValue = document.getElementById('modal-value');
    const btnModalCancel = document.getElementById('btn-modal-cancel');
    const btnModalSave = document.getElementById('btn-modal-save');

    async function loadDomains() {
        try {
            domainsList = await loadJSON('/api/defaults/domains', 'defaults-tab');
            renderDomains(domainsList);
        } catch (e) {
            domainListEl.innerHTML = '<li style="color:red">Failed to load</li>';
        }
    }

    function renderDomains(domains) {
        domainListEl.innerHTML = '';
        domains.forEach(d => {
            const li = document.createElement('li');
            li.textContent = d;
            if (d === currentDomain) li.classList.add('active');
            
            li.addEventListener('click', () => {
                document.querySelectorAll('#domain-list li').forEach(el => el.classList.remove('active'));
                li.classList.add('active');
                loadDomainKeys(d);
            });
            domainListEl.appendChild(li);
        });
    }

    domainSearch.addEventListener('input', (e) => {
        const q = e.target.value.toLowerCase();
        renderDomains(domainsList.filter(d => d.toLowerCase().includes(q)));
    });

    async function loadDomainKeys(domain) {
        const generation = ++domainGeneration;
        currentDomain = domain;
        currentKeys = {};
        domainHeader.textContent = domain;
        btnAddKey.disabled = false;
        keySearch.disabled = false;
        keySearch.value = '';
        keysTableBody.innerHTML = '<tr><td colspan="4">Loading...</td></tr>';
        
        try {
            const res = await fetch(`/api/defaults/domain/${encodeURIComponent(domain)}`);
            if (!res.ok) throw new Error("Failed to load");
            const keys = await res.json();
            if (generation !== domainGeneration) return;
            currentKeys = keys;
            renderKeys(currentKeys);
        } catch (e) {
            if (generation !== domainGeneration) return;
            keysTableBody.innerHTML = `<tr><td colspan="4" style="color:red">Failed to load keys or domain is empty</td></tr>`;
            currentKeys = {};
        }
    }

    function detectType(val) {
        if (typeof val === 'boolean') return 'bool';
        if (typeof val === 'number') return Number.isInteger(val) ? 'int' : 'float';
        if (typeof val === 'string') return 'string';
        if (Array.isArray(val)) return 'array';
        if (typeof val === 'object') return 'dict';
        return 'string';
    }

    function renderKeys(keysMap, filter = '') {
        keysTableBody.innerHTML = '';
        const entries = Object.entries(keysMap);
        
        if (entries.length === 0) {
            keysTableBody.innerHTML = '<tr class="empty-state"><td colspan="4">No keys found</td></tr>';
            return;
        }

        let count = 0;
        entries.forEach(([key, val]) => {
            if (filter && !key.toLowerCase().includes(filter.toLowerCase())) return;
            count++;
            
            const tr = document.createElement('tr');
            const type = detectType(val);
            let displayVal = val;
            
            if (type === 'dict' || type === 'array') {
                displayVal = JSON.stringify(val);
                if (displayVal.length > 50) displayVal = displayVal.substring(0, 50) + '...';
            }

            tr.innerHTML = `
                <td style="font-weight:500">${h(key)}</td>
                <td><span class="code-val">${h(type)}</span></td>
                <td style="max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${h(displayVal)}</td>
                <td>
                    <button class="btn edit-text" data-key="${h(key)}" data-type="${h(type)}" data-val='${h(JSON.stringify(val))}'>Edit</button>
                    <button class="btn danger-text" data-key="${h(key)}">Delete</button>
                </td>
            `;
            keysTableBody.appendChild(tr);
        });

        if (count === 0) {
            keysTableBody.innerHTML = '<tr class="empty-state"><td colspan="4">No matches found</td></tr>';
        }

        // Attach listeners
        document.querySelectorAll('.edit-text').forEach(btn => {
            btn.addEventListener('click', (e) => {
                const k = e.target.dataset.key;
                const t = e.target.dataset.type;
                const v = JSON.parse(e.target.dataset.val);
                openModal(k, t, v);
            });
        });

        document.querySelectorAll('.danger-text').forEach(btn => {
            btn.addEventListener('click', async (e) => {
                const k = e.target.dataset.key;
                if (confirm(`Delete key ${k} from ${currentDomain}?`)) {
                    try {
                        const res = await apiFetch(`/api/defaults/domain/${encodeURIComponent(currentDomain)}/key/${encodeURIComponent(k)}`, { method: 'DELETE' });
                        if (!res.ok) throw new Error();
                        showToast(`Deleted ${k}`);
                        loadDomainKeys(currentDomain);
                    } catch {
                        showToast('Failed to delete');
                    }
                }
            });
        });
    }

    keySearch.addEventListener('input', (e) => {
        renderKeys(currentKeys, e.target.value);
    });

    btnAddKey.addEventListener('click', () => {
        openModal('', 'string', '');
    });

    function openModal(key, type, val) {
        if (type === 'dict' || type === 'array') {
            showToast('Editing Dict/Array natively is not supported via this simple UI yet.');
            return;
        }
        
        modalDomain.value = currentDomain;
        modalKey.value = key;
        modalKey.disabled = key !== ''; // Disable key edit if modifying existing
        modalType.value = type;
        modalValue.value = val;
        
        modal.classList.add('active');
    }

    btnModalCancel.addEventListener('click', () => {
        modal.classList.remove('active');
    });

    btnModalSave.addEventListener('click', async () => {
        const key = modalKey.value.trim();
        const type = modalType.value;
        const rawVal = modalValue.value;

        if (!key) return showToast('Key is required');

        let val;
        try { val = ADSView.scalar(type, rawVal); } catch (error) { return showToast(error.message); }
        const saveDomain = modalDomain.value;

        btnModalSave.disabled = true;
        btnModalSave.textContent = 'Saving...';

        try {
            const res = await apiFetch('/api/defaults/key', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    domain: saveDomain,
                    key: key,
                    type: type,
                    value: val
                })
            });

            if (!res.ok) throw new Error(await res.text());
            
            showToast('Key saved successfully');
            modal.classList.remove('active');
            if (currentDomain === saveDomain) loadDomainKeys(saveDomain);
        } catch (e) {
            showToast(`Error: ${e.message}`);
        } finally {
            btnModalSave.disabled = false;
            btnModalSave.textContent = 'Save';
        }
    });

    // Start
    window.ADS = {apiFetch, showToast, loadTweaks, dangerHeaders: () => dangerCapability ? {"X-ADS-Danger-Unlock": dangerCapability} : {}};
    loadTweaks();

    // --- AUTORUNS ---
    async function loadAutoruns() {
        const tbody = document.querySelector('#autoruns-table tbody');
        tbody.innerHTML = '<tr class="empty-state"><td colspan="6">Loading...</td></tr>';
        try {
            autorunsData = await loadJSON('/api/autoruns', 'autoruns-tab');
            renderAutoruns(autorunsData);
        } catch(e) { tbody.innerHTML = '<tr class="empty-state"><td colspan="6">Failed to load</td></tr>'; }
    }

    function renderAutoruns(items) {
        const tbody = document.querySelector('#autoruns-table tbody');
        if (!items || items.length === 0) {
            tbody.innerHTML = '<tr class="empty-state"><td colspan="6">No startup items found</td></tr>';
            return;
        }
        tbody.innerHTML = '';
        items.forEach(item => {
            const tr = document.createElement('tr');
            const typeColor = { LaunchAgent:'#007aff', LaunchDaemon:'#ff9f0a', LoginItem:'#34c759', CronJob:'#af52de', KernelExtension:'#ff3b30' };
            const color = typeColor[item.type] || '#8a8a93';
            tr.innerHTML = `
                <td><span style="color:${color};font-size:11px;font-weight:600;background:${color}1a;padding:2px 6px;border-radius:4px">${h(item.type)}</span></td>
                <td style="font-family:monospace;font-size:12px;max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${h(item.label)}">${h(item.label)}</td>
                <td style="font-family:monospace;font-size:12px;color:var(--text-secondary);max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${h(item.program)}">${h(item.program || '—')}</td>
                <td style="font-size:12px;color:var(--text-secondary)">${h(item.source || '—')}</td>
                <td style="font-size:12px">${item.runAtLoad ? '<span style="color:#34c759">Yes</span>' : '<span style="color:var(--text-secondary)">No</span>'}</td>
                <td>${item.readOnly ? '<span style="font-size:12px;color:var(--text-secondary)">System</span>' :
                    `<button class="btn ${item.enabled ? 'danger-text' : 'edit-text'} autorun-toggle" data-label="${encodeURIComponent(item.label)}" data-enabled="${item.enabled}" style="font-size:12px;padding:3px 10px">${item.enabled ? 'Disable' : 'Enable'}</button>`
                }</td>
            `;
            tbody.appendChild(tr);
        });
        document.querySelectorAll('.autorun-toggle').forEach(btn => {
            btn.addEventListener('click', async (e) => {
                const label = decodeURIComponent(btn.dataset.label);
                const enabled = btn.dataset.enabled === 'true';
                const action = enabled ? 'disable' : 'enable';
                btn.disabled = true; btn.textContent = '...';
                try {
                    const res = await apiFetch(`/api/autoruns/${encodeURIComponent(label)}/${action}`, { method: 'POST' });
                    if (!res.ok) throw new Error(await res.text());
                    showToast(`${action === 'disable' ? 'Disabled' : 'Enabled'}: ${label}`);
                    loadAutoruns();
                } catch(e) { showToast(`Failed: ${e.message}`); loadAutoruns(); }
            });
        });
    }
    document.getElementById('btn-autoruns-refresh').addEventListener('click', loadAutoruns);

    // --- TCPVIEW ---
    async function loadTCPView() {
        if (tcpLoading) return;
        tcpLoading = true;
        try {
            const sockets = await loadJSON('/api/tcpview', 'tcpview-tab');
            const tbody = document.querySelector('#tcpview-table tbody');
            if (!sockets || sockets.length === 0) {
                tbody.innerHTML = '<tr class="empty-state"><td colspan="7">No sockets found</td></tr>';
                return;
            }
            tbody.innerHTML = '';
            const stateColor = { ESTABLISHED:'#34c759', LISTEN:'#007aff', CLOSE_WAIT:'#ff9f0a', TIME_WAIT:'#ff9f0a', CLOSED:'#8a8a93' };
            sockets.forEach(s => {
                const tr = document.createElement('tr');
                const color = stateColor[s.state] || '#8a8a93';
                tr.innerHTML = `
                    <td style="font-family:monospace;font-size:12px">${h(s.pid)}</td>
                    <td style="font-weight:500">${h(s.processName)}</td>
                    <td><span style="font-size:11px;color:#007aff;background:rgba(0,122,255,0.1);padding:2px 6px;border-radius:4px;font-family:monospace">${h(s.protocol)}</span></td>
                    <td style="font-family:monospace;font-size:12px">${h(s.localAddr)}</td>
                    <td style="font-family:monospace;font-size:12px;color:var(--text-secondary)">${h(s.remoteAddr || '—')}</td>
                    <td><span style="font-size:11px;color:${color};background:${color}1a;padding:2px 6px;border-radius:4px;font-weight:600">${h(s.state || '—')}</span></td>
                    <td style="font-size:12px;color:var(--text-secondary)">${h(s.user)}</td>
                `;
                tbody.appendChild(tr);
            });
            document.getElementById('tcpview-status').textContent = `${sockets.length} sockets · ${new Date().toLocaleTimeString()}`;
        } catch(e) { document.querySelector('#tcpview-table tbody').innerHTML = '<tr class="empty-state"><td colspan="7">Failed to load</td></tr>'; } finally { tcpLoading = false; }
    }

    tcpLiveToggle.addEventListener('change', () => {
        clearInterval(tcpLiveInterval); tcpLiveInterval = null;
        if (tcpLiveToggle.checked) {
            tcpLiveInterval = setInterval(loadTCPView, 3000);
        } else {
            clearInterval(tcpLiveInterval);
        }
    });

    // --- PROCESS EXPLORER ---
    async function loadProcesses() {
        const tbody = document.querySelector('#proc-table tbody');
        tbody.innerHTML = '<tr class="empty-state"><td colspan="7">Loading...</td></tr>';
        try {
            allProcesses = await loadJSON('/api/processes', 'procexp-tab');
            renderProcesses(allProcesses);
        } catch(e) { tbody.innerHTML = '<tr class="empty-state"><td colspan="7">Failed to load</td></tr>'; }
    }

    function renderProcesses(procs) {
        const tbody = document.querySelector('#proc-table tbody');
        tbody.innerHTML = '';
        if (!procs || procs.length === 0) {
            tbody.innerHTML = '<tr class="empty-state"><td colspan="7">No processes</td></tr>';
            return;
        }
        procs.forEach(p => {
            const tr = document.createElement('tr');
            tr.style.cursor = 'pointer';
            const cpuColor = p.cpu > 50 ? '#ff3b30' : p.cpu > 20 ? '#ff9f0a' : 'inherit';
            const cmd = p.command || p.name || '';
            tr.innerHTML = `
                <td style="font-family:monospace;font-size:12px">${h(p.pid)}</td>
                <td style="font-weight:500">${h(p.name)}</td>
                <td style="font-size:12px;color:var(--text-secondary)">${h(p.user)}</td>
                <td style="font-family:monospace;font-size:12px;color:${cpuColor}">${(p.cpu||0).toFixed(1)}%</td>
                <td style="font-family:monospace;font-size:12px">${(p.mem||0).toFixed(1)}%</td>
                <td style="font-family:monospace;font-size:12px;color:var(--text-secondary)">${h(p.state||'?')}</td>
                <td style="font-size:12px;color:var(--text-secondary);max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${h(cmd)}">${h(cmd)}</td>
            `;
            tr.addEventListener('click', () => showProcessDetail(p));
            tbody.appendChild(tr);
        });
    }

    document.getElementById('proc-search').addEventListener('input', (e) => {
        const q = e.target.value.toLowerCase();
        renderProcesses(allProcesses.filter(p => p.name.toLowerCase().includes(q) || String(p.pid).includes(q) || (p.user||'').toLowerCase().includes(q)));
    });

    async function showProcessDetail(p) {
        const generation = ++detailGeneration;
        const panel = document.getElementById('proc-detail-panel');
        document.getElementById('proc-detail-title').textContent = `${p.name} (PID ${p.pid})`;
        document.getElementById('proc-detail-content').innerHTML = '<div style="color:var(--text-secondary)">Loading...</div>';
        panel.style.display = 'block';
        try {
            const detail = await loadJSON(`/api/processes/${encodeURIComponent(p.pid)}`, 'procexp-tab');
            if (generation !== detailGeneration) return;
            const section = (title, items) => items && items.length > 0
                ? `<div style="margin-bottom:16px"><div style="font-weight:600;margin-bottom:6px;color:var(--text-primary)">${title} <span style="font-size:11px;color:var(--text-secondary)">(${items.length})</span></div>${items.slice(0,50).map(f=>`<div style="font-family:monospace;font-size:11px;color:var(--text-secondary);word-break:break-all;margin-bottom:2px">${h(f)}</div>`).join('')}${items.length>50?`<div style="font-size:11px;color:var(--text-secondary)">...+${items.length-50} more</div>`:''}</div>`
                : '';
            document.getElementById('proc-detail-content').innerHTML =
                section('Open Files', detail.openFiles) +
                section('Dylibs', detail.dylibs) +
                section('Sockets', detail.sockets) +
                section('Environment', detail.envVars) + section('Scan warnings', detail.warnings) ||
                '<div style="color:var(--text-secondary)">No additional details available (may require elevated permissions)</div>';
        } catch(e) {
            if (generation !== detailGeneration) return;
            document.getElementById('proc-detail-content').innerHTML = '<div style="color:var(--danger)">Failed to load details</div>';
        }
    }

    document.getElementById('btn-proc-detail-close').addEventListener('click', () => {
        detailGeneration++;
        document.getElementById('proc-detail-panel').style.display = 'none';
    });
    document.getElementById('btn-proc-refresh').addEventListener('click', loadProcesses);

    // --- RELIABILITY MONITOR ---
    async function loadReliability() {
        const tbody = document.querySelector('#reliability-table tbody');
        tbody.innerHTML = '<tr class="empty-state"><td colspan="6">Loading...</td></tr>';
        try {
            const events = await loadJSON('/api/reliability', 'reliability-tab');
            if (!events || events.length === 0) {
                tbody.innerHTML = '<tr class="empty-state"><td colspan="6">No crash/hang reports found</td></tr>';
                return;
            }
            tbody.innerHTML = '';
            const typeColor = { Crash:'#ff3b30', Hang:'#ff9f0a', Panic:'#ff3b30', Spin:'#af52de', Wakeup:'#007aff' };
            events.forEach(ev => {
                const tr = document.createElement('tr');
                tr.style.cursor = 'pointer';
                const color = typeColor[ev.type] || '#8a8a93';
                const ts = ev.timestamp ? new Date(ev.timestamp).toLocaleString() : '—';
                tr.innerHTML = `
                    <td style="font-size:12px;color:var(--text-secondary);white-space:nowrap">${ts}</td>
                    <td><span style="font-size:11px;color:${color};background:${color}1a;padding:2px 6px;border-radius:4px;font-weight:600">${h(ev.type)}</span></td>
                    <td style="font-weight:500">${h(ev.appName)}</td>
                    <td style="font-size:12px;color:var(--text-secondary)">${h(ev.version||'—')}</td>
                    <td style="font-size:12px;color:var(--text-secondary)">${h(ev.os||'—')}</td>
                    <td style="font-size:12px;color:var(--text-secondary);max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${h(ev.summary||'')}">${h(ev.summary||'—')}</td>
                `;
                tr.addEventListener('click', () => {
                    document.getElementById('reliability-detail-title').textContent = `${ev.appName} — ${ev.type} at ${ts}`;
                    document.getElementById('reliability-detail-body').textContent = ev.summary || '(no summary)';
                    document.getElementById('reliability-detail').style.display = 'block';
                });
                tbody.appendChild(tr);
            });
        } catch(e) { tbody.innerHTML = '<tr class="empty-state"><td colspan="6">Failed to load</td></tr>'; }
    }

    document.getElementById('btn-reliability-refresh').addEventListener('click', loadReliability);
    document.getElementById('btn-reliability-close').addEventListener('click', () => {
        document.getElementById('reliability-detail').style.display = 'none';
    });
});
