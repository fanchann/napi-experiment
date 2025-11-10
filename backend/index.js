import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(import.meta.url);

// Add the native library path to LD_LIBRARY_PATH
const libPath = path.join(__dirname, 'native/lib');
process.env.LD_LIBRARY_PATH = process.env.LD_LIBRARY_PATH 
  ? `${libPath}:${process.env.LD_LIBRARY_PATH}`
  : libPath;

const addon = require(path.join(__dirname, './build/Release/addon.node'));


export {addon};

