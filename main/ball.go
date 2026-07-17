components {
  id: "ball"
  component: "/main/graffat/ball.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"ball\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/spirtet.atlas\"\n"
  "}\n"
  ""
  position {
    x: -10.0
    y: -13.0
  }
  scale {
    x: 0.44
    y: 0.44
    z: 0.44
  }
}
