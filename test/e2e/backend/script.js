import { browser } from 'k6/browser';
import { testSuite } from './testSuite.js';  // Import the testSuite function

 // smoke test
export let options = {
    thresholds: {
      checks: ['rate == 1.00'],  // Fail the test if any checks fail
      http_req_failed: ['rate == 0.00'],  // Ensure no requests fail
    },
    vus: 1,
    iterations: 1,
  };


export default async function () {
   const res = `http://${__ENV.URL}/`
    const context = await browser.newContext();
    const page = await context.newPage();
  
    try {
      await page.goto(res);
      testSuite(page)
    } finally {
      await page.close();
    }
  }


/*
  export const options = {
    scenarios: {
      ui: {
        executor: 'shared-iterations',
        options: {
          browser: {
            type: 'chromium',
          },
        },
      },
    },
    thresholds: {
      checks: ['rate==1.0'],
    },
  };*/