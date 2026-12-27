from dataclasses import dataclass

from jinja2 import DictLoader, Environment, StrictUndefined

PAGE = """\
<h1>{{ title }}</h1>
{% if comments %}
<ul>
  {% for comment in comments %}
  <li>{{ comment.author }}: {{ comment.text }}</li>
  {% endfor %}
</ul>
{% else %}
<p>No comments yet.</p>
{% endif %}
"""


@dataclass
class Comment:
    author: str
    text: str


# Create it once. To load a folder, use FileSystemLoader("templates").
env = Environment(
    loader=DictLoader({"page.html": PAGE}),
    autoescape=True,  # off by default!
    undefined=StrictUndefined,  # a missing name is an error, not blank
    trim_blocks=True,
    lstrip_blocks=True,
)


def render(title: str, comments: list[Comment]) -> str:
    return env.get_template("page.html").render(title=title, comments=comments)


if __name__ == "__main__":
    print(render("Hello", [Comment("Ada", "<script>alert(1)</script>")]))
