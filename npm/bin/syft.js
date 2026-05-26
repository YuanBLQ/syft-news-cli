#!/usr/bin/env node

const { spawn } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const PLATFORM_PACKAGES = [
  {
    platform: "darwin",
    arch: "arm64",
    packageName: "@orionarm/syft-cli-darwin-arm64",
    packageDir: "syft-cli-darwin-arm64",
    binaryName: "syft",
  },
  {
    platform: "darwin",
    arch: "x64",
    packageName: "@orionarm/syft-cli-darwin-x64",
    packageDir: "syft-cli-darwin-x64",
    binaryName: "syft",
  },
  {
    platform: "linux",
    arch: "arm64",
    packageName: "@orionarm/syft-cli-linux-arm64",
    packageDir: "syft-cli-linux-arm64",
    binaryName: "syft",
  },
  {
    platform: "linux",
    arch: "x64",
    packageName: "@orionarm/syft-cli-linux-x64",
    packageDir: "syft-cli-linux-x64",
    binaryName: "syft",
  },
  {
    platform: "win32",
    arch: "x64",
    packageName: "@orionarm/syft-cli-win32-x64",
    packageDir: "syft-cli-win32-x64",
    binaryName: "syft.exe",
  },
];

function resolveInstalledBinary(packageRoot, platform, arch) {
  const target = PLATFORM_PACKAGES.find(
    (item) => item.platform === platform && item.arch === arch
  );
  if (!target) {
    throw new Error(
      `Unsupported platform for @orionarm/syft-cli: ${platform} ${arch}`
    );
  }

  try {
    const packageJsonPath = require.resolve(`${target.packageName}/package.json`, {
      paths: [packageRoot],
    });
    return path.join(path.dirname(packageJsonPath), "bin", target.binaryName);
  } catch (_) {
    const workspaceBinaryPath = path.resolve(
      packageRoot,
      "packages",
      target.packageDir,
      "bin",
      target.binaryName
    );
    if (fs.existsSync(workspaceBinaryPath)) {
      return workspaceBinaryPath;
    }
    throw new Error(
      `Unable to find ${target.packageName}. Reinstall @orionarm/syft-cli for ${platform} ${arch}.`
    );
  }
}

function main() {
  let binaryPath;
  try {
    binaryPath = resolveInstalledBinary(
      path.resolve(__dirname, ".."),
      process.platform,
      process.arch
    );
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    console.error(message);
    process.exit(1);
  }

  const child = spawn(binaryPath, process.argv.slice(2), {
    stdio: "inherit",
    windowsHide: false,
  });

  child.on("error", (error) => {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  });

  child.on("exit", (code, signal) => {
    if (signal) {
      process.kill(process.pid, signal);
      return;
    }
    process.exit(code ?? 1);
  });
}

main();
