const {test} = require('node:test');
const assert = require('node:assert/strict');
const {escapeHTML,scalar,readNDJSON} = require('./view-utils.js');
test('external strings cannot inject markup',()=>assert.equal(escapeHTML(`<img src="x" onerror='evil()'>&`),'&lt;img src=&quot;x&quot; onerror=&#39;evil()&#39;&gt;&amp;'));
test('typed preferences reject lossy input',()=>{
 for(const [type,value] of [['int','1.5'],['int','9007199254740993'],['float','Infinity'],['float','2oops'],['bool','yes']]) assert.throws(()=>scalar(type,value));
 assert.equal(scalar('bool','false'),false);assert.equal(scalar('float','1e2'),100);assert.equal(scalar('string','  x  '),'  x  ');
});
function response(chunks){return new Response(new ReadableStream({start(c){for(const s of chunks)c.enqueue(new TextEncoder().encode(s));c.close();}}));}
test('scan stream handles split records',async()=>{
 const events=[];await readNDJSON(response(['{"type":"pro','gress"}\n{"type":"complete"}']),e=>events.push(e));assert.equal(events.length,2);
});
test('scan stream rejects truncation and server errors',async()=>{
 await assert.rejects(readNDJSON(response(['{"type":"progress"}\n']),()=>{}),/before completion/);
 await assert.rejects(readNDJSON(response(['{"type":"error","error":"timeout"}\n']),()=>{}),/timeout/);
});
