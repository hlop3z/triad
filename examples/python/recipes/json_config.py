from pydantic import BaseModel, ConfigDict, ValidationError


class Config(BaseModel):
    model_config = ConfigDict(extra="forbid")  # an unknown field is an error

    host: str  # required
    port: int = 8080  # optional, with a default
    proxy: str | None = None  # optional, and None means not set


def parse(text: str) -> Config:
    return Config.model_validate_json(text)


def main() -> None:
    config = parse('{"host": "localhost"}')
    print(config.model_dump_json(exclude_none=True))

    for bad in ('{"port": 80}', '{"host": "a", "prot": 80}'):
        try:
            parse(bad)
        except ValidationError as exc:
            for error in exc.errors():
                print(error["loc"][0], error["msg"])


if __name__ == "__main__":
    main()
