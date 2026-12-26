import { chromium, expect } from '@playwright/test';
import { AxeBuilder } from '@axe-core/playwright';
import { execFileSync } from 'node:child_process';
import assert from 'node:assert/strict';

const url = process.argv[2];
const browser = await chromium.launch({ channel:'chromium' });
try {
  for (const width of [1440,390]) {
    const context=await browser.newContext({viewport:{width,height:900}});
    const page=await context.newPage();
    const errors=[];
    page.on('pageerror',e=>errors.push(e.message));
    const audit = async () => {
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth),width);
      const results=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21a','wcag21aa']).analyze();
      assert.deepEqual(results.violations.map(v=>[v.id,v.nodes.map(n=>n.target)]),[]);
    };
    await page.goto(url);
    await audit();
    if (width===1440) {
      const docs=await context.newPage();
      const queue=new Set([url]);
      for(const target of queue){
        const response=await docs.goto(target);
        assert.equal(response.status(),200,target);
        for (const href of await docs.locator('a[href],img[src]').evaluateAll(nodes=>nodes.map(n=>n.href||n.src))) {
          if(!href.startsWith(url)) continue;
          const path=href.split('#')[0];
          if(path.endsWith('.html') || path===url) queue.add(path);
          else assert.equal((await docs.request.get(path)).status(),200,path);
        }
      }
      await docs.close();
    }
    for (const dest of ['Documentation','Get started','Try demo']) {
      await page.getByRole('link',{name:dest,exact:true}).first().click();
      await expect(page.locator('h1')).toBeVisible();
    }
    await expect(page.locator('#inspect')).toContainText('71.80 USD');
    await audit();
    const tabs=page.locator('#tabs');
    for (const name of ['Activity','Matches','Exceptions','Decisions','Runs','Close']) {
      await tabs.getByText(name,{exact:true}).click();
      const list=page.locator('#list');
      await expect(list.getByRole('table',{name})).toBeVisible();
      const filter=page.getByLabel('Filter records');
      await filter.selectOption({index:1});
      await expect(list.locator('tbody tr').first()).toBeVisible();
      await filter.selectOption({index:0});
      await page.getByRole('searchbox').fill('nonexistent');
      await expect(page.locator('#count')).toContainText('0 of');
      await page.getByRole('searchbox').clear();
      for (const item of await list.getByRole('link').all()){
        await item.click();
        await expect(page.locator('#inspect h2')).toHaveText(await item.innerText());
        await expect(page).toHaveURL(new RegExp((await item.getAttribute('href'))+'$'));
      }
      await audit();
    }
    const hash=await page.locator('aside code').textContent();
    const [download]=await Promise.all([page.waitForEvent('download'),page.getByText('Download synthetic evidence ZIP').click()]);
    const verified=JSON.parse(execFileSync(process.env.RECONCILE_BIN || '../bin/reconcile',['verify','--checkpoint',hash,await download.path()]));
    assert.equal(verified.Hash,hash);
    assert.equal(await page.locator('input[type=file],input[type=password]').count(),0);
    assert.deepEqual(errors,[]);
    await context.close();
    console.log(width,'px passed, checkpoint sequence',verified.Sequence);
  }
} finally { await browser.close(); }
