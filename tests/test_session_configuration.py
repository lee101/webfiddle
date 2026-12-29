import pytest

from main import session_key


@pytest.mark.parametrize("value", [None, "", "changeme", " " * 48])
def test_signing_key_required(monkeypatch, value):
    if value is None:
        monkeypatch.delenv("SECRET_KEY", raising=False)
    else:
        monkeypatch.setenv("SECRET_KEY", value)
    with pytest.raises(RuntimeError, match="SECRET_KEY"):
        session_key()


def test_template_text_is_escaped():
    from main import templates
    from mirror.mirror import templates as mirror_templates

    for engine in (templates, mirror_templates):
        page = engine.env.from_string("{{ value }}")
        assert page.render(value="<b>example</b>") == "&lt;b&gt;example&lt;/b&gt;"
