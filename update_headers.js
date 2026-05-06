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

    // We will find <template #header> block and replace it manually.
    const regex = /<template #header>([\s\S]*?)<\/template>/g;
    content = content.replace(regex, (match, inner) => {
        // Find title
        let titleMatch = inner.match(/<span(?: class="title")?>(.*?)<\/span>/);
        if (!titleMatch) return match; // skip if no title found
        let title = titleMatch[1];

        // Find anything that looks like buttons or tags
        let otherContent = inner.replace(/<div class="card-header[^>]*>/, '')
                                .replace(/<div class="header-left">/, '')
                                .replace(/<span(?: class="title")?>.*?<\/span>/, '')
                                .replace(/<\/div>/g, '')
                                .trim();

        if (!otherContent) {
            return `<div class="page-title">${title}</div>`;
        } else {
            return `<div class="page-title-container">\n        <div class="page-title">${title}</div>\n        <div>\n          ${otherContent}\n        </div>\n      </div>`;
        }
    });

    if (original !== content) {
      fs.writeFileSync(filePath, content, 'utf8');
      console.log('Updated:', filePath);
    }
  }
});
