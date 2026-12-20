Ext.require(['*']);

Ext.onReady(function () {
    Ext.state.Manager.setProvider(Ext.create('Ext.state.CookieProvider'));

    Ext.apply(Ext.form.field.VTypes, {
        omnibar: function (url) {
            return /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(url);
        },
        omnibarText: 'Network error',
        omnibarMask: /[\d\.]/i
    });

    window.viewport = Ext.create('Ext.panel.Panel', {
        renderTo: Ext.Element.get('main-content'),
        height: '100%',
        width: '100%',
        layout: {
            type: 'border',
            padding: 5
        },
        defaults: {
            split: true
        },
        items: [
            {
                region: 'west',
                cls: 'wf-pane-options',
                collapsible: true,
                collapsed: window.innerWidth < 900,
                title: 'Options',
                split: true,
                width: '21%',
                minWidth: 180,
                autoScroll: true,
                bodyPadding: 10,
                stateId: 'westRegion',
                stateful: true,
                items: [
                    {
                        xtype: 'textfield',
                        allowBlank: true,
                        name: 'fiddle_title',
                        id: 'title',
                        width: '100%',
                        emptyText: 'name your fiddle'
                    },
                    {
                        xtype: 'textarea',
                        allowBlank: true,
                        name: 'fiddle_description',
                        id: 'description',
                        title: 'description',
                        width: '100%',
                        emptyText: 'description'
                    },
                    {
                        xtype: 'textfield',
                        allowBlank: true,
                        name: 'start_url',
                        id: 'start_url',
                        width: '100%',
                        emptyText: 'starting url'
                    },
                    {
                        xtype: 'component',
                        html: '<div id="wf-templates" class="wf-templates"><div class="wf-templates_title">Starter Templates</div><div class="wf-templates_list" id="wf-templates-list"></div></div>'
                    }
                ]
            },
            {
                region: 'center',
                cls: 'wf-pane-js',
                html: '<div id="js-editor" class="code-editor"></div>',
                title: 'JavaScript',
                minHeight: 80
            },
            {
                region: 'south',
                cls: 'wf-pane-css',
                height: '50%',
                split: true,
                collapsible: false,
                title: 'CSS',
                minHeight: 60,
                html: '<div id="css-editor" class="code-editor"></div>',
                weight: -100
            },
            {
                region: 'east',
                cls: 'wf-pane-preview',
                floatable: true,
                split: true,
                width: '40%',
                minWidth: 180,
                minHeight: 140,
                html: '<div id="web-frame" class="web-frame"></div>',
                tools: [
                    {
                        xtype: 'textfield',
                        allowBlank: false,
                        name: 'current_url',
                        anchor: '95%',
                        width: '100%',
                        emptyText: 'www.example.com'
                    }
                ],
                title: 'URL'
            }
        ]
    });
    main.setup();
});
