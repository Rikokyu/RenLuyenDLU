import assert from "node:assert/strict";
import test from "node:test";

globalThis.sessionStorage ??= {
  getItem: () => null,
  removeItem: () => {},
  setItem: () => {},
};

const [{ apiClient }, { getActivityThumbnail }] = await Promise.all([
  import("./apiClient.js"),
  import("./activityService.js"),
]);

test("thumbnail lookup treats an absent cover as empty and checks attachments", async () => {
  const originalGet = apiClient.get;
  const requestedUrls = [];
  apiClient.get = async (url) => {
    requestedUrls.push(url);
    if (url.endsWith("/activities/42/image")) {
      return { status: 204, data: null };
    }
    if (url.endsWith("/activities/42/attachments")) {
      return { data: { data: [] } };
    }
    throw new Error(`Unexpected request: ${url}`);
  };

  try {
    assert.equal(await getActivityThumbnail(42), null);
    assert.equal(requestedUrls.length, 2);
    assert.match(requestedUrls[0], /\/activities\/42\/image$/);
    assert.match(requestedUrls[1], /\/activities\/42\/attachments$/);
  } finally {
    apiClient.get = originalGet;
  }
});

test("thumbnail lookup falls back after a legacy 404 and propagates other failures", async () => {
  const originalGet = apiClient.get;
  const requestedUrls = [];
  const attachmentBlob = new Blob(["image"]);
  apiClient.get = async (url) => {
    requestedUrls.push(url);
    if (url.endsWith("/activities/42/image")) {
      throw { response: { status: 404 } };
    }
    if (url.endsWith("/activities/42/attachments")) {
      return { data: { data: [{ id: 7, contentType: "image/png" }] } };
    }
    if (url.endsWith("/activities/42/attachments/7")) {
      return { data: attachmentBlob };
    }
    throw new Error(`Unexpected request: ${url}`);
  };

  try {
    assert.equal(await getActivityThumbnail(42), attachmentBlob);
    assert.equal(requestedUrls.length, 3);

    apiClient.get = async () => {
      throw { response: { status: 503 } };
    };
    await assert.rejects(getActivityThumbnail(42), (error) => error.response?.status === 503);
  } finally {
    apiClient.get = originalGet;
  }
});
