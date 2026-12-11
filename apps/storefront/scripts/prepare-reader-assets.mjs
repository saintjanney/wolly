import {cp,mkdir} from 'node:fs/promises';
import {createRequire} from 'node:module';
import path from 'node:path';
const require=createRequire(import.meta.url);
const source=path.dirname(require.resolve('pdfjs-dist/package.json'));
const target=new URL('../public/reader-assets/pdfjs/',import.meta.url);
await mkdir(target,{recursive:true});
await cp(path.join(source,'build/pdf.worker.min.mjs'),new URL('pdf.worker.min.mjs',target));
for(const directory of ['wasm','cmaps','standard_fonts'])await cp(path.join(source,directory),new URL(directory,target),{recursive:true});
