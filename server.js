// Serves the exported site for Hostinger's Node.js hosting.
const express = require("express");
const fs = require("fs");
const path = require("path");

const root = __dirname;
const publicDir = path.join(root, "public");
const sitePath = path.join(root, "content", "site.json");
const site = JSON.parse(fs.readFileSync(sitePath, "utf8"));

if (!site.meetup_url) {
  console.error("content/site.json is missing meetup_url");
  process.exit(1);
}
if (!fs.existsSync(path.join(publicDir, "index.html"))) {
  console.error("public/index.html is missing. Run: go run ./cmd/export");
  process.exit(1);
}

const port = process.env.PORT || 3000;
const app = express();
app.disable("x-powered-by");

app.use((req, res, next) => {
  res.set("Content-Security-Policy", [
    "default-src 'self'",
    "script-src 'self'",
    "style-src 'self' https://fonts.googleapis.com",
    "font-src 'self' https://fonts.gstatic.com",
    "img-src 'self' data: https:",
    "connect-src 'self'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; "));
  res.set("X-Content-Type-Options", "nosniff");
  res.set("X-Frame-Options", "DENY");
  res.set("Referrer-Policy", "strict-origin-when-cross-origin");
  res.set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()");
  res.set("Cross-Origin-Opener-Policy", "same-origin");
  if (process.env.ENVIRONMENT === "production") {
    res.set("Strict-Transport-Security", "max-age=63072000; includeSubDomains");
  }
  next();
});

const permanent = {
  "/about": "/",
  "/contact": "/#contact",
  "/team": "/organisers",
  "/speakers": "/speaking",
  "/sponsor": "/sponsors",
  "/conduct": "/code-of-conduct",
};

app.use((req, res, next) => {
  const target = permanent[req.path];
  if (target) {
    res.redirect(301, target);
    return;
  }
  if (req.path === "/events" || req.path === "/events/" || req.path === "/meetup" || req.path === "/meetup/" || req.path === "/gallery" || req.path === "/gallery/") {
    res.redirect(302, site.meetup_url);
    return;
  }
  next();
});

app.get("/health", (req, res) => {
  res.set("Cache-Control", "no-store");
  res.json({ status: "ok" });
});

app.use((req, res, next) => {
  res.locals.fingerprinted = Object.prototype.hasOwnProperty.call(req.query, "v");
  if (req.method !== "GET" && req.method !== "HEAD") {
    next();
    return;
  }
  const rel = req.path.replace(/^\/+/, "");
  if (!rel || rel.endsWith("/")) {
    next();
    return;
  }
  const index = path.resolve(publicDir, rel, "index.html");
  if (index.startsWith(publicDir + path.sep) && fs.existsSync(index)) {
    res.sendFile(index);
    return;
  }
  next();
});

app.use(express.static(publicDir, {
  index: "index.html",
  redirect: false,
  setHeaders(res, filePath) {
    if (filePath.includes(`${path.sep}static${path.sep}`)) {
      res.set("Cache-Control", res.locals.fingerprinted
        ? "public, max-age=31536000, immutable"
        : "public, max-age=3600");
    }
    if (filePath.endsWith(".ics")) {
      res.set("Content-Type", "text/calendar; charset=utf-8");
      res.set("Content-Disposition", `attachment; filename="${path.basename(filePath)}"`);
    }
  },
}));

app.use((req, res) => {
  res.status(404).sendFile(path.join(publicDir, "404.html"), (err) => {
    if (err) {
      res.status(404).type("text/plain").send("Page not found");
    }
  });
});

app.listen(port, "0.0.0.0", () => {
  console.log(`Listening on ${port}`);
});
