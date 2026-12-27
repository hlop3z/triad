// region program
use minijinja::{
    Environment, UndefinedBehavior, context, syntax::SyntaxConfig, value::Serde,
};
use serde::Serialize;

const PAGE: &str = r#"<h1>{{ title }}</h1>
{% if comments %}
<ul>
  {% for comment in comments %}
  <li>{{ comment.author }}: {{ comment.text }}</li>
  {% endfor %}
</ul>
{% else %}
<p>No comments yet.</p>
{% endif %}
"#;

#[derive(Serialize)]
struct Comment {
    author: String,
    text: String,
}

// Create it once, and share it.
fn environment() -> Result<Environment<'static>, minijinja::Error> {
    let mut env = Environment::new();
    env.set_undefined_behavior(UndefinedBehavior::Strict); // missing name: error
    env.set_syntax(
        SyntaxConfig::builder().trim_blocks(true).lstrip_blocks(true).build()?,
    );
    env.add_template("page.html", PAGE)?; // escapes because the name ends in .html
    Ok(env)
}

fn render(
    env: &Environment,
    title: &str,
    comments: &[Comment],
) -> Result<String, minijinja::Error> {
    env.get_template("page.html")?
        .render(context! { title, comments => Serde(comments) })
}

fn main() -> anyhow::Result<()> {
    let comment =
        Comment { author: "Ada".into(), text: "<script>alert(1)</script>".into() };
    println!("{}", render(&environment()?, "Hello", &[comment])?);
    Ok(())
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn renders() {
        let mut env = environment().unwrap();
        assert_eq!(
            render(&env, "A & B", &[]).unwrap().trim_end(),
            "<h1>A &amp; B</h1>\n<p>No comments yet.</p>"
        );
        let comment = Comment { author: "Ada".into(), text: "<b>".into() };
        assert_eq!(
            render(&env, "Hi", &[comment]).unwrap().trim_end(),
            "<h1>Hi</h1>\n<ul>\n  <li>Ada: &lt;b&gt;</li>\n</ul>"
        );
        assert!(env.render_str("{{ nope }}", context! {}).is_err());
        env.add_template("page.txt", "{{ x }}").unwrap();
        let text = env.get_template("page.txt").unwrap();
        assert_eq!(text.render(context! { x => "<" }).unwrap(), "<");
    }
}
