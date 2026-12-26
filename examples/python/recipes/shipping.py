from typing import Protocol


class Rates(Protocol):
    def per_kilo(self, country: str) -> int: ...


def quote(rates: Rates, country: str, kilos: int) -> int:
    """The shipping price in cents. Orders of 20 kg or more get 10% off."""
    if kilos <= 0:
        raise ValueError(f"weight must be positive, got {kilos}")
    price = rates.per_kilo(country) * kilos
    return price * 9 // 10 if kilos >= 20 else price
