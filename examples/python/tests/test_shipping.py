import unittest

from recipes.shipping import quote


class FakeRates:
    def __init__(self) -> None:
        self.asked: list[str] = []

    def per_kilo(self, country: str) -> int:
        self.asked.append(country)
        return 100


class QuoteTest(unittest.TestCase):
    def test_price(self):
        cases = [
            ("one kilo", 1, 100),
            ("just under the discount", 19, 1900),
            ("discount starts", 20, 1800),
        ]
        for name, kilos, want in cases:
            with self.subTest(name):
                self.assertEqual(quote(FakeRates(), "PT", kilos), want)

    def test_asks_for_the_right_country(self):
        rates = FakeRates()
        quote(rates, "PT", 1)
        self.assertEqual(rates.asked, ["PT"])

    def test_rejects_a_weight_of_zero(self):
        with self.assertRaisesRegex(ValueError, "must be positive"):
            quote(FakeRates(), "PT", 0)
