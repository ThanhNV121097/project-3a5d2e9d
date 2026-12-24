-- Accent- and case-insensitive text for `q=` search (DATA-002 pt 4).
--
-- Built on translate(), not the unaccent extension: the extension is installed
-- into whichever schema is first on the search path, and an IMMUTABLE function
-- that names it breaks wherever that differs. translate() has no such
-- dependency, and listing the upper-case letters too keeps the result
-- independent of the database's locale (lower() only folds ASCII under C).
CREATE FUNCTION chot_tr(x text, src text, dst text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$ SELECT translate(x, src, repeat(dst, char_length(src))) $$;

CREATE FUNCTION chot_unaccent(x text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$
    SELECT lower(
        chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(chot_tr(x,
            'àáảãạăằắẳẵặâầấẩẫậÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬ', 'a'),
            'èéẻẽẹêềếểễệÈÉẺẼẸÊỀẾỂỄỆ', 'e'),
            'ìíỉĩịÌÍỈĨỊ', 'i'),
            'òóỏõọôồốổỗộơờớởỡợÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢ', 'o'),
            'ùúủũụưừứửữựÙÚỦŨỤƯỪỨỬỮỰ', 'u'),
            'ỳýỷỹỵỲÝỶỸỴ', 'y'),
            'đĐ', 'd'),
            'çÇ', 'c'),
            'ñÑ', 'n'),
            'üÜ', 'u'))
    $$;
