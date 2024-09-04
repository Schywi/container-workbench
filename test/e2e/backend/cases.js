import chai, { describe, it, expect } from 'https://jslib.k6.io/k6chaijs/4.3.4.3/index.js';
chai.config.logFailures = true; // Enable logging for failures




function carouselScenarios(){
    const review = {
        testIdPrefix: "current_reviews_template",
        numElements: 3,
        isVisible: {
            entity: `Review carousel`,
        },
        timeToWait: 31000, // in ms
        hasStatus: {
            url: "/update-carousel", 
            status: 286, 
            header: "endSession"
        }
    }

    const reward = {
        testIdPrefix: "carousel_views:rewards_template",
        numElements: 1,
        isVisible: {
            entity: `Reward carousel`,
        },
        timeToWait: 31000, // in ms
        hasStatus: {
            url: "/session/reward",
            status: 286, 
            header: "showVisualNovel"
        }
    }
    return {review, reward}
}
function checkElementVisibility(page, testId, description) {
    it(description, async () => {
      const elementVisible = await page.locator(`[data-testid="${testId}"]`).isVisible();
      expect(elementVisible, `${description} element is visible`).to.be.true;
    });
  }

function iterateAndCheckCarouselElements(page, obj) {
    if (!obj.testIdPrefix)  throw "InvalidObj";
    const {testIdPrefix,numElements, entity , timeToWait , hasStatus} = obj
    describe(`[UI Test] ${testIdPrefix} Verification`, () => {
      for (let i = 0; i < numElements; i++) {
        const testId = `${testIdPrefix}:${i}`;
        checkElementVisibility(page, testId, `${entity} element ${i} is visible`);
  
        it(`should wait for 31 seconds for ${entity}:${testIdPrefix} to update and verify status code 286`, async () => {
          // TODO: Need to change , use locator.wait instead , page.waitFor is not suited for production
          await page.waitForTimeout(timeToWait); // Wait for 31 seconds 
          await checkCarouselStatus(page, hasStatus);
        });
      }
    });
  }


async function checkCarouselStatus(page, hasStatus) {
    if (!hasStatus.url)  throw "InvalidHasStatus";
    const {url, status,header} = hasStatus
    await page.on('request', async (request) => {
    if (request.url() !== url) {
      expect.fail(`Wrong URL found in carousel request: ${request.url()}`);
    }
    
    const response = await request.response();
    expect(response.status(), 'HTMX polling stop status code').to.equal(status);
    expect(response.headers()['HX-Trigger'], 'HX-Trigger header').to.equal(header);
  });
}


function simulateUserInteraction(page) {
  describe('[UI Test] User Interaction', () => {
    it("should click on mission button and check for mission request", async () => {
      await page.locator('[data-testid="missionButtonTemplate"]').click();
      await checkRequest(page, "/mission", 200);
    });
  });
}

async function checkRequest(page, url, expectedStatus) {
  await page.on('request', async (request) => {
    if (request.url() === url) {
      const response = await request.response();
      expect(response.status(), 'Request status').to.equal(expectedStatus);
    }
  });
}

function checkDifficultySelection(page) {
  describe('[UI Test] Difficulty Component Verification', () => {
    checkElementVisibility(page, "difficultyTemplate", "Difficulty component is visible");

    it("should select 'hard' difficulty and verify session request", async () => {
      await page.click('#hard');
      await checkRequest(page, "/session?difficulty=hard", 202);
    });
  });
}

// TODO: Need to add validation for the object input. If it is not possible to destructure the object, it should throw an error.
export function testSuite(page) {
    describe('[UI Test Suite]', () => {
      const {review, reward} = carouselScenarios()
      checkElementVisibility(page, 'indexTemplate', 'Index template is visible');
      checkElementVisibility(page, 'carouselTemplate', 'Carousel template is visible');
     // checkReviewCarousel(page);
      iterateAndCheckCarouselElements(page,review)
      simulateUserInteraction(page);
      checkDifficultySelection(page);
      iterateAndCheckCarouselElements(page,reward)
    });
  }