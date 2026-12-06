import copy
import unittest

from tools.talks.build_import import build, validate


class ImportTests(unittest.TestCase):
    def setUp(self):
        self.source = {'talks': [{'id': 1, 'data_q': '2010-01-01', 'data_a': None,
                                 'name': 'Наталья', 'question': '<p>Вопрос</p>', 'answer': '<p>Ответ</p>'}]}
        self.catalogue = copy.deepcopy(self.source)
        self.catalogue['talks'][0]['translations'] = {
            'en': {'name': 'Natalya', 'question': '<p>Question</p>', 'answer': '<p>Answer</p>'},
            'fr': {'name': 'Natalya', 'question': '<p>Question</p>', 'answer': '<p>Réponse</p>'}}

    def test_valid_and_escaped(self):
        sql = build(self.source, self.catalogue)
        self.assertIn('Talk translation conflict', sql)
        self.assertNotIn('UPDATE public.hram_talk', sql)
        from tools.talks.build_import import literal
        self.assertEqual(literal("a'\r\n\\b"), "E'a''\\r\\n\\\\b'")

    def test_source_loss_detected_independently(self):
        for field in ('question', 'answer', 'name', 'data_q'):
            bad = copy.deepcopy(self.catalogue)
            bad['talks'][0][field] = ''
            with self.assertRaisesRegex(ValueError, 'Source text'):
                validate(self.source, bad)
        for rows in ([], self.catalogue['talks'] * 2):
            with self.assertRaises(ValueError):
                validate(self.source, {'talks': rows})

    def test_missing_or_invented_translations(self):
        for field in ('name', 'question', 'answer'):
            bad = copy.deepcopy(self.catalogue)
            bad['talks'][0]['translations']['fr'][field] = ''
            with self.assertRaises(ValueError):
                validate(self.source, bad)
        self.source['talks'][0]['answer'] = ''
        self.catalogue['talks'][0]['answer'] = ''
        with self.assertRaisesRegex(ValueError, 'invented'):
            validate(self.source, self.catalogue)

    def test_partial_requires_explicit_opt_in_and_guards_all_sources(self):
        self.source['talks'].append(dict(self.source['talks'][0], id=2, question='Untranslated source sentinel'))
        with self.assertRaises(ValueError):
            build(self.source, self.catalogue)
        sql = build(self.source, self.catalogue, partial=True)
        self.assertIn('Untranslated source sentinel', sql.split('CREATE TEMP TABLE expected_translation')[0])
        self.assertNotIn('Untranslated source sentinel', sql.split('CREATE TEMP TABLE expected_translation')[1])
        for bad in ({'talks': []}, {'talks': self.catalogue['talks'] * 2},
                    {'talks': [dict(self.catalogue['talks'][0], id=999)]},
                    {'talks': [dict(self.catalogue['talks'][0], answer='Changed source')]}):
            with self.assertRaises(ValueError):
                build(self.source, bad, partial=True)


if __name__ == '__main__':
    unittest.main()
