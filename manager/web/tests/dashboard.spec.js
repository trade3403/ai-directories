import {test,expect} from '@playwright/test';

const token='synthetic-test-token-only-123456789';
test('read-only dashboard renders fixture, clears stale data, rejects invalid auth',async({page})=>{
  let requests=0;
  await page.route('**/api/v1/publication/report?*',async route=>{
    requests++;
    const req=route.request();
    const query=new URL(req.url()).searchParams;
    expect(req.method()).toBe('GET');
    expect(req.headers().authorization).toBe('Bearer '+token);
    expect(query.get('site_id')).toBe('1');
    expect(query.get('days')).toBe('30');
    if(requests>1) {await route.fulfill({status:401,body:'unauthorized'});return;}
    const trend=Array.from({length:30},(_,i)=>({day:new Date(Date.UTC(2027,0,3-29+i)).toISOString().slice(0,10),total:i===29?2:0,observed:i===29?1:0,missing:i===29?1:0,unavailable:0,other:0}));
    await route.fulfill({json:{site_id:1,domain:'fixture.example.com',as_of:'2027-01-03T00:00:00Z',latest:{total:2,observed:1,missing:1,unavailable:0,unchecked:0,other:0},trend}});
  });
  await page.goto('/');
  await expect(page.getByRole('heading',{name:'外链监控'})).toBeVisible();
  await page.getByLabel('站点 ID').fill('1');
  await page.getByLabel('管理员令牌').fill(token);
  await page.getByRole('button',{name:'查询报表'}).click();
  await expect(page.getByRole('heading',{name:'fixture.example.com'})).toBeVisible();
  await expect(page.getByText('每日检测明细')).toBeVisible();
  await expect(page.getByRole('cell',{name:'2027-01-03'})).toBeVisible();
  await expect(page.getByRole('img',{name:'每日检测次数堆叠柱状图，详细数字见下方表格'})).toBeVisible();
  await page.getByRole('button',{name:'查询报表'}).click();
  await expect(page.getByText('管理员令牌无效')).toBeVisible();
  await expect(page.getByRole('heading',{name:'fixture.example.com'})).toHaveCount(0);
  await page.getByRole('button',{name:'清除'}).click();
  await expect(page.getByLabel('管理员令牌')).toHaveValue('');
  expect(requests).toBe(2);
  expect(await page.evaluate(()=>[localStorage.length,sessionStorage.length])).toEqual([0,0]);
});
