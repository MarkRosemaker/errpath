---
logo:
    alt: 'errpath logo: golang gopher determinedly walking through a blue and red maze'
    source: logo.jpg
    width: 300
---

Package errpath builds error messages that say where in a data structure the problem is.
It is for Go code that checks nested data, such as a JSON or YAML file: each level adds its
own step, and the message shows the whole path.

Example for an error in an OpenAPI: `components.schemas["Pet"].allOf[0]: invalid schema`

Its error types stand for a step of the path (a field, an index or a key) or for what is
wrong at its end (a required value is missing, or a value is invalid). Any other error can
stand at the end too.
