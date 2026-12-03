// semantic-release plugin: re-pin the default gateway image (any x.y.z tag, so
// explicit `:latest` sample images are left alone) to the latest stable
// inference-gateway release in the kubebuilder marker, the controller fallback,
// the e2e expectation and the CRDs generated from the marker. Rewriting the
// generated CRDs with the same literal keeps `task manifests` reproducible, and
// @semantic-release/git commits every file.
const assert = require("node:assert");
const fs = require("node:fs");

const IMAGE = "ghcr.io/inference-gateway/inference-gateway";
const LATEST_RELEASE_URL =
  "https://api.github.com/repos/inference-gateway/inference-gateway/releases/latest";
const SEMVER = /^\d+\.\d+\.\d+$/;
const IMAGE_TAG = new RegExp(`(${IMAGE.replace(/\./g, "\\.")}:)\\d+\\.\\d+\\.\\d+`, "g");

const FILES = [
  "api/v1alpha1/gateway_types.go",
  "internal/controller/gateway_controller.go",
  "test/e2e/e2e_test.go",
  "config/crd/bases/core.inference-gateway.com_gateways.yaml",
  "manifests/crds.yaml",
  "manifests/install.yaml",
];

function pin(content, version) {
  if (!content.match(IMAGE_TAG)) {
    throw new Error(`No "${IMAGE}:<x.y.z>" reference found`);
  }
  return content.replace(IMAGE_TAG, `$1${version}`);
}

// Image tags drop the leading "v" of the git tag.
async function latestGatewayVersion() {
  const headers = { Accept: "application/vnd.github+json" };
  if (process.env.GITHUB_TOKEN) {
    headers.Authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  }
  const res = await fetch(LATEST_RELEASE_URL, { headers });
  if (!res.ok) {
    throw new Error(`GET ${LATEST_RELEASE_URL} failed: ${res.status}`);
  }
  const version = (await res.json()).tag_name.replace(/^v/, "");
  if (!SEMVER.test(version)) {
    throw new Error(`Unexpected inference-gateway release tag "${version}"`);
  }
  return version;
}

async function prepare(_pluginConfig, { logger }) {
  const version = await latestGatewayVersion();
  for (const file of FILES) {
    const content = await fs.promises.readFile(file, "utf8");
    await fs.promises.writeFile(file, pin(content, version));
    logger.log(`Pinned ${IMAGE} to ${version} in ${file}`);
  }
}

module.exports = { prepare, pin };

if (require.main === module) {
  for (const file of FILES) {
    const pinned = pin(fs.readFileSync(file, "utf8"), "9.8.7");
    assert.equal(pinned.match(/9\.8\.7/g).length, 1, file);
    assert.equal(pin(pinned, "9.8.7"), pinned, file);
  }
  assert.throws(() => pin(`image: ${IMAGE}:latest\n`, "9.8.7"));
  assert.equal(pin(`"${IMAGE}:0.69.1" ${IMAGE}:latest`, "1.2.3"), `"${IMAGE}:1.2.3" ${IMAGE}:latest`);
  console.log("ok");
}
