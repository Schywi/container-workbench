import { browser } from 'k6/browser';
import { testSuite } from './cases.js';  // Import the testSuite function
import http from 'k6/http';
/*
 // smoke test
export let options = {
    thresholds: {
      checks: ['rate == 1.00'],  // Fail the test if any checks fail
      http_req_failed: ['rate == 0.00'],  // Ensure no requests fail
    },
    vus: 1,
    iterations: 1,
  };*/

  export let options = {
    thresholds: {
      checks: ['rate == 1.00'],  // Fail the test if any checks fail
    //  http_req_failed: ['rate == 0.00'],  // Ensure no requests fail
    },
    scenarios: {
      browser: {
        executor: 'shared-iterations',
        maxDuration: '5m',
        options: {
          browser: {
            type: 'chromium',
          },
        },
      },
    },
  };
  


export default async function () {
  const res = `${__ENV.URL}/`
  const page =  browser.newPage();

  try {
      const response = await page.goto(res);
      testSuite(page)
      console.log("Resposne", response.status())
    }catch (err){
      console.log("Catch error in main function", err);
   }
     finally {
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