const fs = require('fs');
const path = require('path');

const viewsDir = 'd:\\完整版\\erp-main\\src\\views';

function walkDir(dir, callback) {
  fs.readdirSync(dir).forEach(f => {
    let dirPath = path.join(dir, f);
    let isDirectory = fs.statSync(dirPath).isDirectory();
    isDirectory ? walkDir(dirPath, callback) : callback(path.join(dir, f));
  });
}

walkDir(viewsDir, function(filePath) {
  if (filePath.endsWith('.vue')) {
    let content = fs.readFileSync(filePath, 'utf8');
    let original = content;

    const regex = /<template #header>\s*<div class="card-header(?:[^>]*)">\s*<span(?: class="title")?>(.*?)<\/span>(.*?)<\/div>\s*<\/template>/gs;
    
    content = content.replace(regex, (match, title, rest) => {
        let other = rest.trim();
        // remove trailing </div> from rest if any, wait, the regex captures up to the first </div> which is card-header's closing div.
        // If there's nested div, this regex might fail. 
        // Let's do it simpler. We can just use the tool `SearchReplace` for remaining files if there are not many.
        return match;
    });
  }
});
