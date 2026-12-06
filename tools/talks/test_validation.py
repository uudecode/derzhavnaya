import unittest
import json
import tempfile
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from tools.gallery import translate as bridge
from tools.gallery.translate import uid
from tools.talks.translate import validate_translations


class ValidationTests(unittest.TestCase):
    def test_cyrillic_exception_is_exact_and_source_bound(self):
        item = {'id': '1:answer', 'format': 'html', 'source': '<p>Надпись ИНЦИ</p>'}
        rows = [{'id': item['id'], 'en': '<p>Inscription ИНЦИ</p>', 'fr': '<p>Inscription ИНЦИ</p>'}]
        rules = {item['id']: {'source_hash': uid(item['source'], 'html'), 'allowed_cyrillic': ['ИНЦИ']}}
        self.assertTrue(validate_translations([item], rows, {}))
        self.assertFalse(validate_translations([item], rows, rules))
        rows[0]['en'] = '<p>Надпись ИНЦИ</p>'
        self.assertTrue(validate_translations([item], rows, rules))
        rows[0]['en'] = '<p>Inscription ИНЦИ</p>'
        item['source'] += ' changed'
        self.assertTrue(validate_translations([item], rows, rules))

    def test_typo_exception_cannot_hide_changed_age(self):
        item = {'id': '2:question', 'format': 'html', 'source': '<p>ре6енку 1,5 года</p>'}
        rows = [{'id': item['id'], 'en': '<p>child is 1.5 years old</p>', 'fr': '<p>enfant de 1,5 an</p>'}]
        rules = {item['id']: {'source_hash': uid(item['source'], 'html'), 'ignored_source_digits': ['6']}}
        self.assertFalse(validate_translations([item], rows, rules))
        rows[0]['en'] = '<p>child is 2 years old</p>'
        self.assertTrue(validate_translations([item], rows, rules))

    def test_translated_alt_cannot_change_image_url(self):
        item = {'id': '3:answer', 'format': 'html', 'source': '<img src="https://example.org/a.jpg" alt="Икона">'}
        rows = [{'id': item['id'], 'en': '<img src="https://example.org/a.jpg" alt="Icon">', 'fr': '<img src="https://example.org/a.jpg" alt="Icône">'}]
        rules = {item['id']: {'source_hash': uid(item['source'], 'html'), 'localized_attributes': {'alt': {'en': 'Icon', 'fr': 'Icône'}}}}
        self.assertFalse(validate_translations([item], rows, rules))
        rows[0]['en'] = rows[0]['en'].replace('/a.jpg', '/b.jpg')
        self.assertTrue(validate_translations([item], rows, rules))

    def test_credit_error_is_not_retried(self):
        args = SimpleNamespace(namespace='test', secret='test', field='test', url='https://example.org', ssh='test')
        response = SimpleNamespace(returncode=0, stdout=json.dumps({'error': {'status': 429, 'message': 'You have no credits remaining.'}}))
        with tempfile.TemporaryDirectory() as directory, patch.object(bridge.subprocess, 'run', return_value=response) as run, patch.object(bridge.time, 'sleep') as sleep:
            with self.assertRaisesRegex(RuntimeError, 'no credits remaining'):
                bridge.call(args, 'test', 'test', {}, Path(directory)/'call.json')
            self.assertEqual(run.call_count, 1)
            sleep.assert_not_called()

    def test_transient_ssh_failure_retries_and_cache_avoids_new_calls(self):
        args = SimpleNamespace(namespace='test', secret='test', field='test', url='https://example.org', ssh='test')
        result = {'choices': [{'finish_reason': 'stop', 'message': {'content': json.dumps({'items': []})}}]}
        responses = [SimpleNamespace(returncode=255, stdout=''), SimpleNamespace(returncode=0, stdout=json.dumps(result))]
        with tempfile.TemporaryDirectory() as directory, patch.object(bridge.subprocess, 'run', side_effect=responses) as run, patch.object(bridge.time, 'sleep'):
            path = Path(directory)/'call.json'
            self.assertEqual(bridge.call(args, 'test', 'test', {}, path), [])
            self.assertEqual(bridge.call(args, 'test', 'test', {}, path), [])
            self.assertEqual(run.call_count, 2)


if __name__ == '__main__':
    unittest.main()
