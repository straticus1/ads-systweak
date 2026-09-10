document.addEventListener('DOMContentLoaded', () => {
    const $ = id => document.getElementById(id);
    const form = $('wizard-form'), scan = $('wizard-scan'), cancel = $('wizard-cancel');
    const stage = $('wizard-stage'), apply = $('wizard-apply'), stop = $('wizard-stop-apply');
    const status = $('wizard-status'), progress = $('wizard-progress'), results = $('wizard-results');
    let controller, profile, staged = [], findings = [], complete = false, stopped = false;
    function lockProfile(locked) { for (const input of form.querySelectorAll('select,input')) input.disabled = locked; scan.disabled = locked; }
    const selected = () => [...results.querySelectorAll('input:checked')].map(input => input.value);
    const invalidateStage = () => { staged = []; apply.disabled = true; stage.disabled = !complete || !selected().length; };
    function addFinding(finding) {
        findings.push(finding);
        const card = document.createElement('div'); card.className = 'wizard-result';
        const label = document.createElement('label');
        if (finding.recommended) { const input = document.createElement('input'); input.type = 'checkbox'; input.value = finding.id; input.checked = true; input.addEventListener('change', invalidateStage); label.append(input); }
        label.append(document.createTextNode(finding.name + (finding.recommended ? '' : ` — ${finding.state}`)));
        card.append(label);
        for (const text of [finding.reason, finding.compatibility, 'Activation: ' + finding.restart, finding.error]) {
            if (text) { const p = document.createElement('p'); p.textContent = text; card.append(p); }
        }
        results.append(card);
    }
    form.addEventListener('change', () => { complete = false; stage.disabled = true; apply.disabled = true; staged = []; status.textContent = 'Profile changed. Scan again to refresh recommendations.'; });
    form.addEventListener('submit', async event => {
        event.preventDefault();
        profile = {userType: $('wizard-user').value, priority: $('wizard-priority').value, trackpad: $('wizard-trackpad').checked, networkShares: $('wizard-network').checked};
        complete = false; findings = []; staged = []; results.replaceChildren(); stage.disabled = true; apply.disabled = true;
        controller = new AbortController(); lockProfile(true); cancel.disabled = false;
        progress.value = 0; progress.max = 1; status.textContent = 'Checking relevant preferences…';
        try {
            const res = await ADS.apiFetch('/api/wizard/scan', {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(profile),signal:controller.signal});
            if (!res.ok) throw new Error(await res.text());
            await ADSView.readNDJSON(res, event => {
                progress.max = event.total || 1; progress.value = event.completed;
                status.textContent = `Checked ${event.completed} of ${event.total} preferences.`;
                if (event.finding) addFinding(event.finding);
            });
            complete = true; invalidateStage();
            const recommended = findings.filter(f => f.recommended).length;
            const unknown = findings.filter(f => !['applied','off'].includes(f.state)).length;
            status.textContent = `Scan complete: ${recommended} recommendations, ${unknown} unavailable or unchecked. No preferences changed.`;
        } catch (error) { status.textContent = error.name === 'AbortError' ? 'Scan cancelled. No preferences changed. Run a new scan to stage recommendations.' : 'Scan failed: ' + error.message; }
        finally { controller = null; lockProfile(false); cancel.disabled = true; }
    });
    cancel.addEventListener('click', () => controller?.abort());
    stage.addEventListener('click', async () => {
        stage.disabled = true; lockProfile(true);
        const ids = selected();
        for (const input of results.querySelectorAll('input')) input.disabled = true;
        progress.removeAttribute('value'); status.textContent = 'Rechecking selected recommendations and saving the plan…';
        try {
            const res = await ADS.apiFetch('/api/wizard/stage',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({profile,ids})});
            if (!res.ok) throw new Error(await res.text());
            const result = await res.json();
            if (result.dryRun) { status.textContent = 'Dry run: no plan was saved.'; return; }
            staged = result.staged; apply.disabled = false;
            status.textContent = `${staged.length} recommendations staged. No preferences changed yet.`;
        } catch (error) { complete = false; staged = []; apply.disabled = true; status.textContent = 'Plan could not be saved: ' + error.message; }
        finally { progress.max = 1; progress.value = 1; lockProfile(false); for (const input of results.querySelectorAll('input')) input.disabled = false; }
    });
    stop.addEventListener('click', () => { stopped = true; stop.disabled = true; status.textContent = 'Stopping after the current change finishes…'; });
    apply.addEventListener('click', async () => {
        const chosen = findings.filter(f => staged.includes(f.id));
        if (!confirm('Apply these preferences? Some applications may close and need reopening.\n\n' + chosen.map(f => `${f.name}\n${f.restart}`).join('\n\n'))) return;
        stopped = false; apply.disabled = true; stage.disabled = true; stop.disabled = false; lockProfile(true);
        for (const input of results.querySelectorAll('input')) input.disabled = true;
        progress.max = staged.length || 1; progress.value = 0;
        let done = 0; const failures = [];
        for (const id of staged) {
            if (stopped) break;
            status.textContent = `Applying ${done + 1} of ${staged.length}: ${findings.find(f => f.id === id)?.name || id}`;
            try { const res = await ADS.apiFetch(`/api/tweaks/${encodeURIComponent(id)}/apply`,{method:'POST'}); if (!res.ok) throw new Error(await res.text()); const [observed] = await res.json(); if (observed?.state !== "applied") throw new Error(observed?.error || "Command finished, but the preference was not confirmed applied."); }
            catch (error) { failures.push(`${id}: ${error.message}`); }
            progress.value = ++done;
        }
        status.textContent = `${stopped ? 'Stopped' : 'Finished'}: ${done - failures.length} applied, ${failures.length} failed, ${staged.length - done} not attempted. Run another scan to refresh.`;
        for (const failure of failures) { const p = document.createElement('p'); p.textContent = failure; results.append(p); }
        complete = false; staged = []; stop.disabled = true; lockProfile(false);
        await ADS.loadTweaks();
    });
});
