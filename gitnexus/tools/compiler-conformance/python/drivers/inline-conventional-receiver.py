from unittest import TestCase

raises = TestCase().assertRaises

from case import Service, Worker
Service().instance()
Service.conventional()
Service.renamed()
Worker()
with raises(TypeError):
    Worker.missing()
