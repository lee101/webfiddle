package main

// defaultRobotsTxt is served when ../static/robots.txt is not readable, e.g.
// under the systemd TemporaryFileSystem lockdown that hides /sdb-disk/code
// except go-app. Keep it in step with static/robots.txt.
const defaultRobotsTxt = `User-agent: *
Allow: /
Disallow: /*-*/
Disallow: /api/
Disallow: /_ah/
Disallow: /createfiddle
Disallow: /login
Disallow: /register
Disallow: /logout
Allow: /static/

Sitemap: https://webfiddle.net/sitemap.xml
`
