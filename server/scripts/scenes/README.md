# The front page's 3D scenes

These scripts made the files in `public/images/home/{desk,lab,earth}`. They are kept so that a scene can be changed and its light calculated again. The site does not run them. The page no longer shows `hall`, `chess` and `book`, so only their scripts are here; their files and code are in the Git history before January 2027.

- `scene.py` (the desk), `lab.py`, `hall.py`, `chess.py` and `book.py` build a room in Blender (`pip install bpy`). Run with `see` for a preview, or without for the desk. `kit.py` holds what they share.
- `bake.py day|night` (desk) and `lab.py bake` and so on calculate the light. `enc.py` and `enc2.py` clean it and save it as pictures. The number each picture is divided by must match its strength in `resources/js/world/`.
- `earth.py` makes the Earth's pictures from map tiles.
- `obj.mjs`, `pack.mjs`, `pack2.mjs` and `un.mjs` make the models small with glTF Transform.
- They work in `/tmp/bl`, with downloads in `/tmp/as`.

Sources: [Smithsonian Open Access](https://3d.si.edu) (CC0: Triceratops, Bell X-1, Apollo 11, Discovery, Page's induction coil, Morse-Vail key, tangent galvanometer), [Amazon Berkeley Objects](https://amazon-berkeley-objects.s3.amazonaws.com/index.html) (CC BY 4.0: the desk lamp B076VF4KRN; must be credited), NASA Earth Observatory (Blue Marble and Black Marble).
