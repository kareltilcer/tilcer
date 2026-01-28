import "clsx";
import { b as attr } from "../../chunks/attributes.js";
import { e as escape_html } from "../../chunks/escaping.js";
function Login($$renderer, $$props) {
  $$renderer.component(($$renderer2) => {
    let username = "";
    let password = "";
    $$renderer2.push(`<div><h2>${escape_html("Login")}</h2> `);
    {
      $$renderer2.push("<!--[!-->");
    }
    $$renderer2.push(`<!--]--> <form><input type="text" placeholder="Username"${attr("value", username)} required/><br/> <input type="password" placeholder="Password"${attr("value", password)} required/><br/> <button type="submit">${escape_html("Login")}</button></form> <button>${escape_html("Need an account? Register")}</button></div>`);
  });
}
function _page($$renderer, $$props) {
  $$renderer.component(($$renderer2) => {
    $$renderer2.push(`<div class="App"><h1>Personal Todo App</h1> `);
    {
      $$renderer2.push("<!--[-->");
      Login($$renderer2);
    }
    $$renderer2.push(`<!--]--></div>`);
  });
}
export {
  _page as default
};
