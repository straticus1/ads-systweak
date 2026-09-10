document.addEventListener('DOMContentLoaded', () => {
    const $ = id => document.getElementById(id);
    let restorePlan, configPlan, importText = '', job, busy = false, fileGeneration = 0;
    const status = $('recovery-status'), list = $('receipt-list'), preview = $('restore-preview');
    const selected = () => [...list.querySelectorAll('input:checked')].map(input => input.value);
    const invalidateRestore = () => { restorePlan = null; preview.replaceChildren(); $('restore-confirm').disabled = true; };
    const invalidateConfig = () => { configPlan = null; $('config-confirm').disabled = true; $('config-preview').replaceChildren(); };
    function line(parent, text) { const p = document.createElement('p'); p.textContent = text; parent.append(p); }
    async function json(url, options) { const response = await ADS.apiFetch(url, options); if (!response.ok) throw new Error(await response.text()); return response.json(); }
    const post = value => ({method:'POST',headers:{'Content-Type':'application/json',...ADS.dangerHeaders()},body:JSON.stringify(value)});
    function download(name, value) { const url = URL.createObjectURL(new Blob([typeof value === 'string' ? value : JSON.stringify(value,null,2)],{type:'application/json'})); const a = document.createElement('a'); a.href = url; a.download = name; a.click(); setTimeout(()=>URL.revokeObjectURL(url),1000); }
    function lock(value) { busy=value; for(const el of document.querySelectorAll('#recovery-tab button,#recovery-tab input,#recovery-tab select')) el.disabled=value || el.dataset.invalid === "true"; if(!value){$('restore-stop').disabled=true;$('restore-confirm').disabled=!restorePlan;$('config-confirm').disabled=!configPlan;} }
    async function refresh() {
        invalidateRestore(); $('receipt-originals').textContent=''; $('receipt-originals').hidden=true; list.replaceChildren(); status.textContent='Reading backup receipts…';
        const items=await json('/api/recovery/receipts');
        for(const item of items) {
            const card=document.createElement('div');card.className='wizard-result';
            const label=document.createElement('label');const check=document.createElement('input');check.type='checkbox';check.value=item.id;check.disabled=!item.valid;check.dataset.invalid=String(!item.valid);check.dataset.restorable=String(item.canRestore);check.addEventListener('change',invalidateRestore);label.append(check,document.createTextNode(item.name));card.append(label);
            line(card,`${item.kind || 'Invalid receipt'} · ${item.timestamp || 'Unknown date'} · ${item.risk}`);
            line(card,item.canRestore ? `${item.action}. ${item.activation}` : `Blocked: ${item.problem || 'No valid restore path'}`);
            line(card,`Receipt: ${item.id}`);list.append(card);
        }
        status.textContent=`${items.length} receipts. Original values remain hidden until explicitly inspected or exported.`;
    }
    $('receipt-refresh').addEventListener('click',async()=>{if(busy)return;lock(true);try{await refresh();}catch(e){status.textContent=e.message;}finally{lock(false);}});
    $('receipt-select-all').addEventListener('click',()=>{for(const input of list.querySelectorAll('input'))input.checked=input.dataset.restorable==='true';invalidateRestore();});
    async function exportSelected(inspect) {
        if(!selected().length)throw new Error('Select receipts first.');
        const data=await json('/api/recovery/export',post({ids:selected()}));
        if(inspect){const text=$('receipt-originals');text.textContent=JSON.stringify(data,null,2);text.hidden=false;}
        else download('selected-receipts.json',data);
    }
    $('receipt-inspect').addEventListener('click',async()=>{try{await exportSelected(true);}catch(e){status.textContent=e.message;}});
    $('receipt-hide').addEventListener('click',()=>{$('receipt-originals').textContent='';$('receipt-originals').hidden=true;});
    $('receipt-export').addEventListener('click',async()=>{if(!confirm('Export only the selected receipts? Their saved values may contain personal information.'))return;try{await exportSelected(false);}catch(e){status.textContent=e.message;}});
    $('restore-preview-button').addEventListener('click',async()=>{
        lock(true);invalidateRestore();try{
            restorePlan=await json('/api/recovery/preview',post({ids:selected()}));
            for(const item of restorePlan.items)line(preview,`${item.name}: ${item.action} [${item.risk}]. ${item.activation}`);
            line(preview,'Saved values stay hidden. Receipt changes invalidate this plan. Restoring does not change your staged configuration.');
            status.textContent='Review each operation before confirming restore.';
        }catch(e){status.textContent=e.message;}finally{lock(false);}
    });
    $('restore-stop').addEventListener('click',async()=>{if(!job)return;try{await json('/api/recovery/stop/'+encodeURIComponent(job),post({}));$('restore-stop').disabled=true;status.textContent='Stopping after the current restore finishes…';}catch(e){status.textContent=e.message;}});
    $('restore-confirm').addEventListener('click',async()=>{
        if(!restorePlan || !confirm(`Restore ${restorePlan.items.length} selected receipts to their captured original state?`))return;
        const selection={ids:restorePlan.items.map(i=>i.id),revision:restorePlan.revision};lock(true);job=null;
        const progress=$('restore-progress');progress.max=selection.ids.length;progress.value=0;
        try {
            const response=await ADS.apiFetch('/api/recovery/restore',post(selection));if(!response.ok)throw new Error(await response.text());
            await ADSView.readNDJSON(response,event=>{
                if(event.job){job=event.job;$('restore-stop').disabled=false;}
                progress.value=event.completed;status.textContent=`Completed ${event.completed} of ${event.total} restore attempts.`;
                if(event.outcome)line(preview,`${event.outcome.id}: ${event.outcome.status}${event.outcome.error ? ' — '+event.outcome.error : ''}`);
                if(event.type==='complete'){const outcomes=event.outcomes||[];status.textContent=`${event.canceled?'Stopped':'Finished'}: ${outcomes.filter(o=>o.status==='restored').length} restored, ${outcomes.filter(o=>o.status==='failed').length} failed, ${outcomes.filter(o=>o.status==='dry_run').length} simulated. ${event.message || ''} Refresh receipts before another restore.`;}
            });
        }catch(e){status.textContent='Restore interrupted: '+e.message+' Inspect receipts and current state before retrying.';}
        finally{job=null;restorePlan=null;lock(false);}
    });
    $('activity-refresh').addEventListener('click',async()=>{try{const events=await json('/api/activity');const view=$('activity-list');view.replaceChildren();for(const e of events.reverse())line(view,`${e.time} · ${e.operation} · ${e.outcome} · ${e.reference || ''}`);if(!events.length)line(view,'No recorded activity.');}catch(e){status.textContent=e.message;}});
    $('config-export').addEventListener('click',async()=>{try{download('staged-config.json',await json('/api/config/export'));}catch(e){status.textContent=e.message;}});
    $('config-file').addEventListener('change',async event=>{
        const generation=++fileGeneration;invalidateConfig();importText='';const file=event.target.files[0];if(!file)return;
        if(file.size>65536){status.textContent='Config exceeds 64 KiB.';return;}
        try {const text=await file.text();if(generation!==fileGeneration)return;importText=text;status.textContent='Config loaded. Preview its changes before staging.';}catch(error){if(generation===fileGeneration)status.textContent='Cannot read config file: '+error.message;}
    });
    $('config-mode').addEventListener('change',invalidateConfig);
    // Preserve duplicate JSON keys for server validation instead of parsing and
    // reserializing the imported document in the browser.
    const configBody = revision => ({method:'POST',headers:{'Content-Type':'application/json'},body:'{"document":'+importText+',"mode":'+JSON.stringify($('config-mode').value)+',"revision":'+JSON.stringify(revision||'')+'}'});
    $('config-preview-button').addEventListener('click',async()=>{
        if(!importText){status.textContent='Choose a config file first.';return;}lock(true);invalidateConfig();
        try{configPlan=await json('/api/config/preview',configBody());for(const c of configPlan.changes)line($('config-preview'),`${c.name}: ${c.before===null?'not staged':c.before?'on':'off'} → ${c.after===null?'not staged':c.after?'on':'off'} [${c.risk}] ${c.compatibility}`);if(!configPlan.changes.length)line($('config-preview'),'No staged-state changes.');status.textContent='Review the diff. Import only stages settings; it does not apply them or grant approvals.';}
        catch(e){status.textContent=e.message;}finally{lock(false);}
    });
    $('config-confirm').addEventListener('click',async()=>{
        if(!configPlan||!confirm('Save these changes to the staged configuration? No preferences will be applied.'))return;
        lock(true);try{const result=await json('/api/config/import',configBody(configPlan.revision));status.textContent=result.dryRun?'Dry run: config unchanged.':'Staged configuration saved. Review the normal execution plan before applying.';invalidateConfig();}
        catch(e){invalidateConfig();status.textContent=e.message;}finally{lock(false);}
    });
});
