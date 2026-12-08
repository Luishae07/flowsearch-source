from setuptools import find_packages, setup

setup(
    name="flowspider",
    version="1.0",
    packages=find_packages(),
    package_data={"flowspider": ["seeds.txt", "discourse.txt", "lemmycrawl.bin"]},
    entry_points={"scrapy": ["settings = flowspider.settings"]},
    zip_safe=False,
)
