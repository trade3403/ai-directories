import test from 'node:test';
import assert from 'node:assert/strict';
import { reportQuery, validateReport, fetchReport } from './report.js';

const fixture={site_id:1,domain:'example.com',as_of:'2027-01-03T00:00:00Z',latest:{total:2,observed:1,missing:0,unavailable:0,other:0,unchecked:1},trend:[{day:'2027-01-03',total:2,observed:1,missing:1,unavailable:0,other:0}]};
test('query bounds including unsafe site ID',()=>{
  assert.equal(reportQuery('1',7),'/api/v1/publication/report?site_id=1&days=7');
  for(const id of ['',0,'1&days=90','9007199254740992']) assert.throws(()=>reportQuery(id,7));
  for(const days of [0,91,1.5]) assert.throws(()=>reportQuery(1,days));
});
test('validates scope, accounting identity and daily dates',()=>{
  assert.equal(validateReport(fixture,'1',1),fixture);
  assert.throws(()=>validateReport(fixture,'2',1));
  assert.throws(()=>validateReport(fixture,'1',2));
  assert.throws(()=>validateReport({...fixture,latest:{...fixture.latest,observed:99}},'1',1));
  assert.throws(()=>validateReport({...fixture,trend:[{...fixture.trend[0],day:'2027-01-01'}]},'1',1));
});
test('requests same-origin GET with memory token and handles authentication failure',async()=>{
  const token='synthetic-test-token-only-123456789';
  const result=await fetchReport('1',1,token,undefined,async(path,options)=>{
    assert.equal(path,'/api/v1/publication/report?site_id=1&days=1');
    assert.equal(options.headers.Authorization,'Bearer '+token);
    assert.equal(options.method,'GET');
    assert.equal(options.cache,'no-store');
    assert.equal(options.redirect,'error');
    return new Response(JSON.stringify(fixture),{status:200});
  });
  assert.deepEqual(result,fixture);
  await assert.rejects(fetchReport('1',1,token,undefined,async()=>new Response('',{status:401})),/令牌无效/);
  await assert.rejects(fetchReport('1',1,'short',undefined,()=>assert.fail('unexpected request')),/令牌/);
});
