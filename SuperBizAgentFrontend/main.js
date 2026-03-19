// 引入Node.js内置模块
const http = require('http');
const fs = require('fs');
const path = require('path');

// 配置服务端口和静态资源根目录
const PORT = 3000;
const STATIC_DIR = path.join(__dirname); // 静态资源根目录（根据你的实际路径调整）

// 定义常见文件类型的Content-Type映射（解决CSS/JS等资源MIME类型错误问题）
const CONTENT_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.gif': 'image/gif',
  '.ico': 'image/x-icon',
  '.json': 'application/json; charset=utf-8',
  '.txt': 'text/plain; charset=utf-8'
};

// 创建HTTP服务器
const server = http.createServer((req, res) => {
  // 处理根路径，默认指向index.html
  let requestPath = req.url === '/' ? '/index.html' : req.url;

  // 拼接请求文件的完整路径（防止路径遍历攻击）
  const filePath = path.join(STATIC_DIR, requestPath);

  // 获取文件扩展名，用于设置正确的Content-Type
  const extname = path.extname(filePath).toLowerCase();
  const contentType = CONTENT_TYPES[extname] || 'application/octet-stream';

  // 读取并返回静态文件
  fs.readFile(filePath, (err, data) => {
    if (err) {
      // 处理文件不存在或读取错误
      if (err.code === 'ENOENT') {
        res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
        res.end(`错误：${requestPath} 文件未找到！`);
      } else {
        res.writeHead(500, { 'Content-Type': 'text/plain; charset=utf-8' });
        res.end(`服务器错误：${err.message}`);
      }
      console.error('文件读取失败：', err.message);
      return;
    }

    // 成功读取文件，返回对应内容和正确的Content-Type
    res.writeHead(200, { 'Content-Type': contentType });
    res.end(data);
  });
});

// 启动服务器并监听端口
server.listen(PORT, () => {
  console.log(`✅ 服务器已启动，运行在 http://localhost:${PORT}`);
  console.log(`🔗 可访问：http://localhost:${PORT} 或 http://localhost:${PORT}/index.html`);
});

// 监听服务器错误（比如端口被占用）
server.on('error', (err) => {
  if (err.code === 'EADDRINUSE') {
    console.error(`❌ 端口 ${PORT} 已被占用，请更换端口后重试`);
  } else {
    console.error('❌ 服务器启动失败：', err.message);
  }
  process.exit(1); // 退出进程
});
