var main = (function ($) {
    "use strict";
    var self = {};
    var defaultCodeMirrorOptions = {
        gutters: ["note-gutter", "CodeMirror-linenumbers"],
        tabSize: 4,
        indentUnit: 4,
        matchBrackets: true,
        autoCloseBrackets: true,
        lineNumbers: true,
        lineWrapping: true,
        extraKeys: {"Ctrl-Space": "autocomplete"},
        tabMode: 'spaces'
    };

    var STARTER_TEMPLATES = [
        {
            name: 'Dark Mode',
            desc: 'Clean dark theme for any site',
            title: 'dark-mode',
            description: 'Instant dark mode stylesheet for reading at night',
            start_url: 'www.example.com',
            script: '// Add a dark mode class\ndocument.documentElement.classList.add("wf-dark");\n',
            style: 'html, body {\n    background: #0f172a !important;\n    color: #e2e8f0 !important;\n}\ndiv, main, article, section {\n    background: #1e293b !important;\n    color: #f1f5f9 !important;\n    border-radius: 10px;\n}\na { color: #60a5fa !important; }\n'
        },
        {
            name: 'Reader Focus',
            desc: 'Comfortable typography & centered column',
            title: 'reader-mode',
            description: 'Distraction-free reader layout with generous line height',
            start_url: 'www.example.com',
            script: '// Highlight reading time estimate\nvar words = (document.body.innerText || "").trim().split(/\\s+/).length;\nvar mins = Math.max(1, Math.round(words / 200));\nvar badge = document.createElement("div");\nbadge.textContent = mins + " min read";\nbadge.style.cssText = "position:fixed;top:12px;right:12px;background:#0d2a4a;color:#fff;padding:6px 12px;border-radius:999px;font:600 12px sans-serif;z-index:9999;";\ndocument.body.appendChild(badge);\n',
            style: 'body {\n    background: #faf6ee !important;\n    color: #2c241b !important;\n    font-family: Georgia, serif !important;\n    line-height: 1.75 !important;\n    font-size: 18px !important;\n}\ndiv, main, article {\n    max-width: 680px !important;\n    margin: 2rem auto !important;\n    padding: 2rem !important;\n    background: #fffdf8 !important;\n    border-radius: 8px;\n    box-shadow: 0 2px 16px rgba(44,36,27,0.08);\n}\n'
        },
        {
            name: 'Retro Terminal',
            desc: 'Matrix green-on-black CRT look',
            title: 'retro-terminal',
            description: 'Classic green phosphor terminal makeover',
            start_url: 'www.example.com',
            script: '// Add a terminal cursor to the main heading\nvar h1 = document.querySelector("h1");\nif (h1) h1.textContent = "> " + h1.textContent + "_";\n',
            style: 'html, body, div, main {\n    background: #060b06 !important;\n    color: #4ade80 !important;\n    font-family: "Courier New", monospace !important;\n    border-color: #166534 !important;\n}\na { color: #86efac !important; text-decoration: underline !important; }\n'
        },
        {
            name: 'Gradient Card',
            desc: 'Modern hero gradient & floating card',
            title: 'gradient-card',
            description: 'Live JavaScript and CSS remix starter page',
            start_url: 'www.example.com',
            script: '// Customize any page with live JavaScript\nvar heading = document.querySelector("h1");\nif (heading) {\n    heading.textContent = "Edited live with WebFiddle!";\n}\n',
            style: 'body {\n    background: linear-gradient(135deg, #0d2a4a 0%, #1d4e89 100%);\n    color: #f8fafc;\n}\ndiv {\n    background: rgba(255, 255, 255, 0.96) !important;\n    color: #0f172a;\n    border-radius: 12px;\n    box-shadow: 0 20px 50px rgba(0, 0, 0, 0.25);\n}\n'
        }
    ];

    if (typeof currentSavedFiddle === 'undefined') {
        window.currentSavedFiddle = {
            id: '',
            title: '',
            description: '',
            start_url: '',
            script: '',
            style: '',
            script_language: 'javascript',
            style_language: 'css'
        };
    }

    var toastTimer = null;
    self.toast = function (msg, isError) {
        var $t = $('#wf-toast');
        if (!$t.length) return;
        $t.text(msg).toggleClass('is-error', !!isError).addClass('is-visible');
        if (toastTimer) window.clearTimeout(toastTimer);
        toastTimer = window.setTimeout(function () {
            $t.removeClass('is-visible');
        }, 2600);
    };

    var randomId = function () {
        var chars = 'abcdefghijklmnopqrstuvwxyz0123456789';
        var out = '';
        for (var i = 0; i < 6; i++) {
            out += chars.charAt(Math.floor(Math.random() * chars.length));
        }
        return out;
    };

    var copyText = function (text, btn) {
        var done = function () {
            if (!btn) return;
            var $b = $(btn), orig = $b.data('orig') || $b.text();
            $b.data('orig', orig).text('Copied!');
            window.setTimeout(function () { $b.text(orig); }, 2000);
        };
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).then(done, function () {
                fallbackCopy(text);
                done();
            });
        } else {
            fallbackCopy(text);
            done();
        }
    };

    var fallbackCopy = function (text) {
        var ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        try { document.execCommand('copy'); } catch (e) {}
        document.body.removeChild(ta);
    };

    var buildBookmarklet = function (f) {
        var css = JSON.stringify(f.style || '');
        var js = f.script || '';
        var code = '(function(){' +
            'if(' + css + '){var s=document.createElement("style");s.textContent=' + css + ';document.head.appendChild(s);}' +
            'try{' + js + '}catch(e){console.error(e);}' +
            '})();';
        return 'javascript:' + encodeURIComponent(code);
    };

    var buildUserscript = function (f) {
        var host = webutils.removeProtocol(f.start_url || '*').split('/')[0] || '*';
        var match = host === '*' ? '*://*/*' : '*://' + host + '/*';
        var css = JSON.stringify(f.style || '');
        return [
            '// ==UserScript==',
            '// @name         ' + (f.title || 'WebFiddle Remix'),
            '// @description  ' + (f.description || 'Created with WebFiddle.net'),
            '// @version      1.0',
            '// @match        ' + match,
            '// @grant        none',
            '// ==/UserScript==',
            '',
            '(function() {',
            "  'use strict';",
            '  var css = ' + css + ';',
            '  if (css) {',
            '    var style = document.createElement("style");',
            '    style.textContent = css;',
            '    document.head.appendChild(style);',
            '  }',
            f.script || '',
            '})();'
        ].join('\n');
    };

    self.setup = function () {
        if (!$('#js-editor').length || !$('#css-editor').length) return;

        window.jsEditor = CodeMirror($('#js-editor')[0], $.extend({
            mode: {name: "javascript", globalVars: true}
        }, defaultCodeMirrorOptions));

        window.cssEditor = CodeMirror($('#css-editor')[0], $.extend({
            mode: "css"
        }, defaultCodeMirrorOptions));

        jsEditor.getInputField().setAttribute('aria-label', 'JavaScript editor');
        cssEditor.getInputField().setAttribute('aria-label', 'CSS editor');
        Inlet(jsEditor);
        Inlet(cssEditor);

        fiddle.setUp(currentSavedFiddle);
        webFrame.setUp(currentSavedFiddle);

        self.addEditorCompletion(jsEditor, 'js');
        self.addEditorCompletion(cssEditor, 'css');

        // Mobile tabs setup
        var activeTab = 'js';
        var isMobile = function () { return window.innerWidth <= 768; };
        var paneSelectors = {
            js: '.wf-pane-js',
            css: '.wf-pane-css',
            preview: '.wf-pane-preview',
            options: '.wf-pane-options'
        };
        var applyMobileTab = function (tab) {
            activeTab = tab;
            $('#wf-mobile-tabs button').each(function () {
                var isAct = $(this).data('tab') === tab;
                $(this).toggleClass('is-active', isAct).attr('aria-selected', isAct ? 'true' : 'false');
            });
            $('.x-border-layout-ct > .x-panel').removeClass('wf-tab-active');
            if (isMobile()) {
                $('body').addClass('wf-mobile-mode');
                $(paneSelectors[tab]).addClass('wf-tab-active');
                if (tab === 'options' && window.viewport) {
                    var west = window.viewport.down('panel[region=west]');
                    if (west && west.collapsed) west.expand(false);
                }
                window.setTimeout(function () {
                    if (tab === 'js' && window.jsEditor) window.jsEditor.refresh();
                    if (tab === 'css' && window.cssEditor) window.cssEditor.refresh();
                }, 40);
            } else {
                $('body').removeClass('wf-mobile-mode');
            }
        };
        $('#wf-mobile-tabs').on('click', 'button', function () {
            applyMobileTab($(this).data('tab'));
        });

        var setMainHeight = function () {
            var $tip = $('#wf-onboard');
            var $tabs = $('#wf-mobile-tabs');
            var mainHeight = $(window).height()
                - ($('.main-header').outerHeight() || 0)
                - ($tip.is(':visible') ? $tip.outerHeight() : 0)
                - ($tabs.is(':visible') ? $tabs.outerHeight() : 0);
            $('.main-content').height(Math.max(200, mainHeight));
        };

        var refreshUI = function () {
            setMainHeight();
            if (window.viewport && !isMobile()) {
                window.viewport.doLayout();
            }
            applyMobileTab(activeTab);
            if (window.jsEditor) window.jsEditor.refresh();
            if (window.cssEditor) window.cssEditor.refresh();
        };

        $(window).on('resize', refreshUI);
        window.setTimeout(refreshUI, 1000);
        refreshUI();

        // Starter Remix Templates
        var $tplList = $('#wf-templates-list');
        if ($tplList.length) {
            STARTER_TEMPLATES.forEach(function (tpl, idx) {
                var $btn = $('<button type="button" class="wf-tpl-btn"></button>')
                    .attr('data-tpl-idx', idx)
                    .append($('<strong>').text(tpl.name))
                    .append($('<span>').text(tpl.desc));
                $tplList.append($btn);
            });
            $tplList.on('click', '.wf-tpl-btn', function () {
                var tpl = STARTER_TEMPLATES[parseInt($(this).attr('data-tpl-idx'), 10)];
                if (!tpl) return;
                options.setTitle(tpl.title);
                options.setDescription(tpl.description);
                options.setStartUrl(tpl.start_url);
                jsEditor.setValue(tpl.script);
                cssEditor.setValue(tpl.style);
                self.toast('Loaded "' + tpl.name + '" template');
                runFunction();
            });
        }

        var saveFunction = function (evt, callback, forceNewId) {
            if (typeof callback === 'undefined') {
                callback = function () {};
            }
            webutils.setIconLoading('#save');

            var currentFiddle = fiddle.getCurrentFiddle();
            if (forceNewId || !currentFiddle.id || currentFiddle.id === 'd8c4vu') {
                currentFiddle.id = randomId();
            }

            $.ajax({
                url: '/createfiddle',
                type: 'POST',
                data: currentFiddle,
                cache: false,
                success: function (data) {
                    if (data === "success") {
                        webutils.setIconDone('#save');
                        fiddle.setSavedFiddle(currentFiddle);
                        history.replaceState({}, 'fiddle', '/' + webutils.urlencode(currentFiddle.title || 'fiddle') + '-' + currentFiddle.id);
                        self.toast(forceNewId ? 'Forked into a new remix!' : 'Saved!');
                        callback();
                    } else {
                        webutils.setIconDone('#save');
                        self.toast('Save failed — please retry', true);
                    }
                },
                error: function () {
                    webutils.setIconDone('#save');
                    self.toast('Save failed — check your connection', true);
                }
            });
            return false;
        };

        $('#save').on('click', function (evt) {
            evt.preventDefault();
            return saveFunction(evt);
        });
        $('#wf-fork').on('click', function (evt) {
            evt.preventDefault();
            return saveFunction(evt, function () {
                webFrame.navigateTo(fiddle.getSavedFiddle());
            }, true);
        });
        $(document).on('keydown', function (event) {
            if ((event.ctrlKey || event.metaKey) && event.which == 83) {
                event.preventDefault();
                saveFunction(event);
            }
        });

        var escAttr = function (v) {
            return String(v || '').replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
        };
        var showShare = function () {
            var f = fiddle.getSavedFiddle();
            var editorUrl = window.location.origin + '/' + webutils.urlencode(f.title || 'fiddle') + '-' + f.id;
            var fullUrl = window.location.origin + '/' + webutils.urlencode(f.title || 'fiddle') + '-' + f.id + '/' + webutils.removeProtocol(f.start_url || '');
            var text = (f.title ? f.title + ' - ' : '') + 'my remix of ' + webutils.removeProtocol(f.start_url || 'a web page') + ' made with WebFiddle';
            var u = encodeURIComponent(editorUrl), t = encodeURIComponent(text);
            webutils.setModal(
                '<div class="wf-share"><h3>Share your fiddle</h3>' +
                '<label for="wf-share-editor">Editor link (others can see and remix your code)</label>' +
                '<div class="wf-share_row"><input id="wf-share-editor" class="webfiddle-share-link" type="text" readonly value="' + escAttr(editorUrl) + '"><button type="button" class="wf-primary wf-copy" data-target="wf-share-editor">Copy</button></div>' +
                '<label for="wf-share-full">Fullscreen result link</label>' +
                '<div class="wf-share_row"><input id="wf-share-full" class="webfiddle-share-link" type="text" readonly value="' + escAttr(fullUrl) + '"><button type="button" class="wf-copy" data-target="wf-share-full">Copy</button></div>' +
                '<div class="wf-share_socials">' +
                (navigator.share ? '<button type="button" class="wf-primary" id="wf-native-share"><i class="fa fa-share-alt" aria-hidden="true"></i> Share...</button>' : '') +
                '<a class="wf-btn" target="_blank" rel="noopener" href="https://x.com/intent/tweet?url=' + u + '&text=' + t + '"><i class="fa fa-twitter" aria-hidden="true"></i> X / Twitter</a>' +
                '<a class="wf-btn" target="_blank" rel="noopener" href="https://www.facebook.com/sharer/sharer.php?u=' + u + '"><i class="fa fa-facebook" aria-hidden="true"></i> Facebook</a>' +
                '<a class="wf-btn" target="_blank" rel="noopener" href="https://www.reddit.com/submit?url=' + u + '&title=' + t + '"><i class="fa fa-reddit" aria-hidden="true"></i> Reddit</a>' +
                '<a class="wf-btn" target="_blank" rel="noopener" href="https://news.ycombinator.com/submitlink?u=' + u + '&t=' + t + '"><i class="fa fa-hacker-news" aria-hidden="true"></i> Hacker News</a>' +
                '</div>' +
                '<div class="wf-share_exports">' +
                '<span class="wf-share_exports_label">Take your remix anywhere</span>' +
                '<button type="button" id="wf-copy-bookmarklet"><i class="fa fa-bookmark" aria-hidden="true"></i> Copy Bookmarklet</button>' +
                '<button type="button" id="wf-copy-userscript"><i class="fa fa-file-code-o" aria-hidden="true"></i> Copy Userscript</button>' +
                '<a class="wf-btn" target="_blank" rel="noopener" href="' + escAttr(fullUrl) + '"><i class="fa fa-external-link" aria-hidden="true"></i> Open Fullscreen</a>' +
                '</div>' +
                '<p class="wf-share_note">Links show a preview card with your fiddle title and description, so name your fiddle in the Options panel before sharing.</p></div>'
            );
            $('#wf-native-share').on('click', function () {
                navigator.share({title: f.title || 'WebFiddle', text: text, url: editorUrl}).catch(function () {});
            });
            $('.wf-copy').on('click', function () {
                var input = document.getElementById($(this).data('target'));
                if (input) {
                    input.select();
                    copyText(input.value, this);
                }
            });
            $('#wf-copy-bookmarklet').on('click', function () {
                copyText(buildBookmarklet(fiddle.getCurrentFiddle()), this);
            });
            $('#wf-copy-userscript').on('click', function () {
                copyText(buildUserscript(fiddle.getCurrentFiddle()), this);
            });
            window.setTimeout(function () {
                $('#wf-share-editor').focus().select();
            }, 200);
        };

        var shareFunction = function (evt) {
            if (evt) evt.preventDefault();
            var shown = false;
            var open = function () {
                if (!shown) {
                    shown = true;
                    showShare();
                }
            };
            saveFunction(evt, open);
            window.setTimeout(open, 5000);
            return false;
        };
        $('#share').on('click', shareFunction);

        var runFunction = function (evt) {
            if (evt) evt.preventDefault();
            webutils.setIconLoading('#webfiddle_run');
            if (isMobile()) {
                applyMobileTab('preview');
            }
            saveFunction(evt, function () {
                webutils.setIconDone('#webfiddle_run');
                webFrame.navigateTo(fiddle.getSavedFiddle());
            });
            return false;
        };
        $('#webfiddle_run').on('click', runFunction);
        $(document).on('keydown', function (event) {
            if ((event.ctrlKey || event.metaKey) && event.which == 13) {
                event.preventDefault();
                runFunction(event);
            }
        });

        var fixAlts = function () {
            $('img:not([alt])').attr('alt', '');
        };
        fixAlts();
        window.setTimeout(fixAlts, 2500);

        var tipKey = 'wf_onboard_seen_v1', $tip = $('#wf-onboard');
        var tipSeen = false;
        try { tipSeen = !!window.localStorage.getItem(tipKey); } catch (e) {}
        var hideTip = function () {
            $tip.attr('hidden', true);
            try { window.localStorage.setItem(tipKey, '1'); } catch (e) {}
            refreshUI();
        };
        if (tipSeen) {
            $tip.attr('hidden', true);
        }
        $('#wf-onboard-close').on('click', hideTip);
        $('#wf-onboard-try').on('click', function () {
            hideTip();
            if (isMobile()) applyMobileTab('js');
            jsEditor.focus();
            jsEditor.setCursor(jsEditor.lineCount(), 0);
        });
        $('#webfiddle_run, #save, #share, #wf-fork').on('click', function () {
            if (!$tip.attr('hidden')) hideTip();
        });

        $('#login-link').on('click', function (evt) {
            evt.preventDefault();
            var html = nunjucks.render('templates/login_form.jinja2', {
                action: '/login',
                submit_label: 'Login',
                login: true
            });
            webutils.setModal(html);
            return false;
        });

        $(document).on('click', '#register-link', function (evt) {
            evt.preventDefault();
            var html = nunjucks.render('templates/login_form.jinja2', {
                action: '/register',
                submit_label: 'Register',
                login: false
            });
            webutils.setModal(html);
            return false;
        });
    };

    self.addEditorCompletion = function (editor, type) {
        var times = 0;
        editor.on('keypress', function (codeMirror, event) {
            var isAlphabetical = event.which >= 97 && event.which <= 122;
            if (isAlphabetical) {
                times++;
            } else {
                times = 0;
            }
            var hashKey = (event.which == 35 && event.shiftKey);
            var dotKey = event.which == 46;
            if (times >= 1 || hashKey || dotKey) {
                editor.showHint({completeSingle: false});
            }
            if (type == 'css') {
                webFrame.setCSS(editor.getValue());
            }
        });

        editor.on('change', function () {
            if (type == 'css') {
                webFrame.setCSS(editor.getValue());
            }
        });
    };

    return self;
})(jQuery);
