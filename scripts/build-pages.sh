#!/usr/bin/env bash
set -euo pipefail

rm -rf dist
mkdir -p dist
cp frontend/index.html dist/index.html
cp -R frontend/src dist/src

GOOS=js GOARCH=wasm go build -o dist/main.wasm ./web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/wasm_exec.js

sed -i '/<script type="module" src=".\/src\/main.js"><\/script>/c\    <script src="./wasm_exec.js"></script>\n    <script>\n      window.calculadoraWasmReady = (async () => {\n        const go = new Go();\n        const bytes = await fetch("./main.wasm").then(response => response.arrayBuffer());\n        const result = await WebAssembly.instantiate(bytes, go.importObject);\n        go.run(result.instance);\n      })();\n    </script>\n    <script type="module" src="./src/main.js"></script>' dist/index.html
