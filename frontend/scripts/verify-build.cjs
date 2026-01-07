const fs = require('fs');
const path = require('path');
const distPath = path.resolve(__dirname, '..', 'dist', 'index.html');
if (!fs.existsSync(distPath)) {
  console.error('dist/index.html not found. Build might have failed.');
  process.exit(1);
}
console.log('dist directory verified:', distPath);
