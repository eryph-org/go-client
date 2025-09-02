#!/usr/bin/env node

const { execSync } = require('child_process');
const path = require('path');
const fs = require('fs');

console.log('🔨 Eryph Go Client Build Script');

// Build targets
const platforms = [
    { GOOS: 'windows', GOARCH: 'amd64', ext: '.exe' },
    { GOOS: 'windows', GOARCH: 'arm64', ext: '.exe' },
    { GOOS: 'linux', GOARCH: 'amd64', ext: '' },
    { GOOS: 'linux', GOARCH: 'arm64', ext: '' },
    { GOOS: 'darwin', GOARCH: 'amd64', ext: '' },
    { GOOS: 'darwin', GOARCH: 'arm64', ext: '' }
];

// Get version info from git or environment
function getVersionInfo() {
    try {
        const version = process.env.VERSION || execSync('git describe --tags --always --dirty', { encoding: 'utf8' }).trim();
        const commit = execSync('git rev-parse HEAD', { encoding: 'utf8' }).trim();
        const date = new Date().toISOString();
        return { version, commit, date };
    } catch (error) {
        console.warn('⚠️  Warning: Could not get git version info, using defaults');
        return {
            version: process.env.VERSION || 'dev',
            commit: 'unknown',
            date: new Date().toISOString()
        };
    }
}

// Create build directory
function ensureBuildDir() {
    const buildDir = path.join(process.cwd(), 'build');
    if (fs.existsSync(buildDir)) {
        fs.rmSync(buildDir, { recursive: true });
    }
    fs.mkdirSync(buildDir, { recursive: true });
    return buildDir;
}

// Build for a specific platform
function buildPlatform(platform, buildDir, versionInfo) {
    const { GOOS, GOARCH, ext } = platform;
    const { version, commit, date } = versionInfo;
    
    // Create platform-specific directory
    const platformDir = path.join(buildDir, `${GOOS}-${GOARCH}`);
    const outputName = `eryph-cli${ext}`;
    const outputPath = path.join(platformDir, outputName);
    
    console.log(`📦 Building ${GOOS}/${GOARCH}...`);
    
    // Create platform directory
    if (!fs.existsSync(platformDir)) {
        fs.mkdirSync(platformDir, { recursive: true });
    }
    
    // Build flags for version embedding (both main and compute package)
    const ldflags = [
        `-X main.version=${version}`,
        `-X main.commit=${commit}`, 
        `-X main.date=${date}`,
        `-X github.com/eryph-org/go-client/compute.version=${version}`,
        `-X github.com/eryph-org/go-client/compute.commit=${commit}`,
        `-X github.com/eryph-org/go-client/compute.date=${date}`
    ].join(' ');
    
    try {
        execSync(`go build -ldflags="${ldflags}" -o "${outputPath}" ./cmd/eryph-cli`, {
            env: { ...process.env, GOOS, GOARCH },
            stdio: 'pipe'
        });
        
        // Get file size for reporting
        const stats = fs.statSync(outputPath);
        const sizeKB = Math.round(stats.size / 1024);
        
        console.log(`  ✅ Built ${platformDir}/${outputName} (${sizeKB} KB)`);
        return { success: true, platform: `${GOOS}/${GOARCH}`, size: sizeKB, path: `${platformDir}/${outputName}` };
    } catch (error) {
        console.error(`  ❌ Failed to build ${GOOS}/${GOARCH}`);
        console.error(`     Error: ${error.message}`);
        return { success: false, platform: `${GOOS}/${GOARCH}`, error: error.message };
    }
}

// Main build process
function main() {
    console.log('📋 Starting multi-platform build...\n');
    
    // Get version information
    const versionInfo = getVersionInfo();
    console.log(`📌 Version: ${versionInfo.version}`);
    console.log(`📌 Commit: ${versionInfo.commit.substring(0, 8)}`);
    console.log(`📌 Date: ${versionInfo.date}\n`);
    
    // Ensure build directory exists
    const buildDir = ensureBuildDir();
    console.log(`📁 Build directory: ${buildDir}\n`);
    
    // Build for each platform
    const results = [];
    for (const platform of platforms) {
        const result = buildPlatform(platform, buildDir, versionInfo);
        results.push(result);
    }
    
    // Summary
    console.log('\n📊 Build Summary:');
    const successful = results.filter(r => r.success);
    const failed = results.filter(r => !r.success);
    
    console.log(`  ✅ Successful: ${successful.length}/${results.length}`);
    if (successful.length > 0) {
        successful.forEach(r => {
            console.log(`     ${r.path} (${r.size} KB)`);
        });
    }
    
    if (failed.length > 0) {
        console.log(`  ❌ Failed: ${failed.length}/${results.length}`);
        failed.forEach(r => {
            console.log(`     ${r.platform}: ${r.error}`);
        });
    }
    
    const totalSize = successful.reduce((sum, r) => sum + r.size, 0);
    console.log(`\n📦 Total build size: ${Math.round(totalSize / 1024)} MB`);
    
    if (failed.length > 0) {
        console.log('\n❌ Build completed with errors');
        process.exit(1);
    } else {
        console.log('\n🎉 Build completed successfully!');
        console.log(`   Binaries available in: ${buildDir}`);
    }
}

// Handle errors gracefully
process.on('uncaughtException', (error) => {
    console.error('\n❌ Unexpected error during build:');
    console.error(error.message);
    process.exit(1);
});

process.on('unhandledRejection', (error) => {
    console.error('\n❌ Unhandled promise rejection:');
    console.error(error.message);
    process.exit(1);
});

// Run the build
main();